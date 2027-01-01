/*
 * The Composer packages of the application, sent once per PHP-FPM (or Apache, FrankenPHP...) start and again when they
 * change (contract §2.4): openlog compares them with the known vulnerabilities. Names and versions only.
 * SPDX-License-Identifier: Apache-2.0
 */
#include "ol.h"
#include "ol_composer.h"

#include <fcntl.h>
#include <sys/mman.h>
#include <sys/stat.h>
#include <unistd.h>

#define OL_PKG_MAX_FILE (8 * 1024 * 1024)
#define OL_PKG_SLOTS 128
#define OL_PKG_RECHECK_NS (300ULL * 1000000000ULL) /* a worker looks for a deployment every 5 minutes */
#define OL_PKG_RETRY_NS (10ULL * 1000000000ULL)    /* without Composer, not every request walks over its included files */
#define OL_PKG_CLI_NS (5ULL * 1000000000ULL)       /* a command that is over sooner is not reported */

/*
 * What was sent, shared by all workers: the page is mapped in the master before it forks. Without that, each of a
 * hundred workers, and every one that replaces another, would read the file and send the same list.
 */
static uint64_t *ol_pkg_sent;
static uint64_t ol_pkg_start;

void ol_packages_minit(void)
{
	void *p = mmap(NULL, OL_PKG_SLOTS * sizeof(uint64_t), PROT_READ | PROT_WRITE, MAP_SHARED | MAP_ANONYMOUS, -1, 0);
	ol_pkg_sent = p == MAP_FAILED ? NULL : (uint64_t *) p;
	ol_pkg_start = ol_mono_ns();
}

void ol_packages_mshutdown(void)
{
	if (ol_pkg_sent) {
		munmap(ol_pkg_sent, OL_PKG_SLOTS * sizeof(uint64_t));
		ol_pkg_sent = NULL;
	}
}

static uint64_t ol_fnv(uint64_t h, const void *p, size_t n)
{
	const unsigned char *s = (const unsigned char *) p;
	while (n--) {
		h = (h ^ *s++) * 1099511628211ULL;
	}
	return h;
}

/* true for the one process that claims key first; a full table claims nothing. */
static bool ol_pkg_claim(uint64_t key)
{
	int i;
	if (key == 0) {
		key = 1;
	}
	for (i = 0; i < OL_PKG_SLOTS; i++) {
		uint64_t seen = 0;
		if (__atomic_compare_exchange_n(&ol_pkg_sent[i], &seen, key, false, __ATOMIC_RELAXED, __ATOMIC_RELAXED)) {
			return true;
		}
		if (seen == key) {
			return false;
		}
	}
	return false;
}

/* vendor/composer/ClassLoader.php is loaded by every application that uses Composer's autoloader. */
static bool ol_pkg_find(char *path, size_t cap)
{
	static const char loader[] = "/composer/ClassLoader.php";
	static const char list[] = "/composer/installed.json";
	zend_string *file;
	ZEND_HASH_FOREACH_STR_KEY(&EG(included_files), file) {
		size_t dir;
		if (file == NULL || ZSTR_LEN(file) <= sizeof(loader) - 1 || ZSTR_VAL(file)[0] != '/') {
			continue;
		}
		dir = ZSTR_LEN(file) - (sizeof(loader) - 1);
		if (memcmp(ZSTR_VAL(file) + dir, loader, sizeof(loader) - 1) != 0 || dir + sizeof(list) > cap) {
			continue;
		}
		memcpy(path, ZSTR_VAL(file), dir);
		memcpy(path + dir, list, sizeof(list));
		return true;
	} ZEND_HASH_FOREACH_END();
	return false;
}

/* Called after a transaction was sent, so the request's own message never waits for this. */
void ol_packages_report(void)
{
	char path[1024];
	struct stat st;
	uint64_t now, key = 14695981039346656037ULL;
	const char *service;
	char *buf;
	size_t n = 0;
	int fd;

	if (!OLG(report_packages) || ol_pkg_sent == NULL) {
		return;
	}
	now = ol_mono_ns();
	if (now < OLG(pkg_next) || (OLG(is_cli) && now - ol_pkg_start < OL_PKG_CLI_NS)) {
		return;
	}
	if (!ol_pkg_find(path, sizeof(path))) {
		OLG(pkg_next) = now + OL_PKG_RETRY_NS; /* another script may load it */
		return;
	}
	OLG(pkg_next) = now + OL_PKG_RECHECK_NS;
	if (stat(path, &st) != 0 || !S_ISREG(st.st_mode) || st.st_size <= 0 || st.st_size > OL_PKG_MAX_FILE) {
		return;
	}
	service = getenv("OPENLOG_SERVICE_NAME");
	if (service == NULL || *service == '\0') {
		service = OLG(service_name) ? OLG(service_name) : "";
	}
	key = ol_fnv(key, path, strlen(path) + 1);
	key = ol_fnv(key, service, strlen(service) + 1);
	key = ol_fnv(key, &st.st_mtime, sizeof(st.st_mtime));
	key = ol_fnv(key, &st.st_size, sizeof(st.st_size));
	if (!ol_pkg_claim(key)) {
		return;
	}
	fd = open(path, O_RDONLY | O_CLOEXEC);
	if (fd < 0) {
		return;
	}
	buf = (char *) malloc((size_t) st.st_size); /* not the request's memory: see ol_composer.c */
	while (buf != NULL && n < (size_t) st.st_size) {
		ssize_t r = read(fd, buf + n, (size_t) st.st_size - n);
		if (r <= 0) {
			break;
		}
		n += (size_t) r;
	}
	close(fd);
	if (buf != NULL && n == (size_t) st.st_size) {
		ol_emit_packages(buf, n);
	}
	free(buf);
}
