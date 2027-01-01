/*
 * A reader for the one JSON document this needs. Decoding installed.json with PHP's own json_decode() would take several
 * megabytes of the request's memory, and running out of it while a request ends would be the application's fatal error.
 * This walks over the text once, copies nothing but names and versions, and never allocates.
 * SPDX-License-Identifier: Apache-2.0
 */
#include "ol_composer.h"

typedef struct {
	const char *p;
	const char *end;
} ol_js;

typedef struct {
	const char *p;
	size_t n;
} ol_slice;

static void js_ws(ol_js *j)
{
	while (j->p < j->end && (*j->p == ' ' || *j->p == '\n' || *j->p == '\r' || *j->p == '\t')) {
		j->p++;
	}
}

static bool js_is(ol_js *j, char c)
{
	js_ws(j);
	if (j->p < j->end && *j->p == c) {
		j->p++;
		return true;
	}
	return false;
}

static bool js_peek(ol_js *j, char c)
{
	js_ws(j);
	return j->p < j->end && *j->p == c;
}

/* The text between the quotes, still escaped. */
static bool js_string(ol_js *j, ol_slice *out)
{
	const char *s;
	if (!js_is(j, '"')) {
		return false;
	}
	for (s = j->p; j->p < j->end; j->p++) {
		if (*j->p == '"') {
			out->p = s;
			out->n = (size_t) (j->p - s);
			j->p++;
			return true;
		}
		if (*j->p == '\\' && ++j->p == j->end) {
			break;
		}
	}
	return false;
}

/* Passes one value of any kind; nesting is counted and not recursed into, so depth costs nothing. */
static bool js_skip(ol_js *j)
{
	uint32_t depth = 0;
	ol_slice s;
	do {
		js_ws(j);
		if (j->p >= j->end) {
			return false;
		}
		switch (*j->p) {
			case '{': case '[':
				depth++;
				j->p++;
				break;
			case '}': case ']':
				if (depth == 0) {
					return false;
				}
				depth--;
				j->p++;
				break;
			case '"':
				if (!js_string(j, &s)) {
					return false;
				}
				break;
			case ',': case ':':
				if (depth == 0) {
					return false;
				}
				j->p++;
				break;
			default: { /* number, true, false, null */
				const char *from = j->p;
				while (j->p < j->end && (OL_ISALNUM(*j->p) || *j->p == '-' || *j->p == '+' || *j->p == '.')) {
					j->p++;
				}
				if (j->p == from) {
					return false;
				}
				break;
			}
		}
	} while (depth > 0);
	return true;
}

static bool slice_eq(const ol_slice *a, const char *lit)
{
	size_t n = strlen(lit);
	return a->n == n && memcmp(a->p, lit, n) == 0;
}

/* Package names and versions are plain ASCII; the one escape PHP writes in them is "\/". Anything else is not one. */
static size_t plain(char *dst, size_t cap, const ol_slice *s)
{
	size_t i, n = 0;
	for (i = 0; i < s->n; i++) {
		char c = s->p[i];
		if (c == '\\' && i + 1 < s->n && s->p[i + 1] == '/') {
			continue;
		}
		if (n == cap || !(OL_ISALNUM(c) || strchr("-_./+#@~", c) != NULL) || c == '\0') {
			return 0;
		}
		dst[n++] = c;
	}
	return n;
}

static bool is_dev(ol_js dev, const ol_slice *name)
{
	ol_slice s;
	while (js_string(&dev, &s)) { /* dev starts behind the '[' */
		if (s.n == name->n && memcmp(s.p, name->p, s.n) == 0) {
			return true;
		}
		if (!js_is(&dev, ',')) {
			break;
		}
	}
	return false;
}

/* The array of packages; dev.p is NULL without a list of development packages. */
static bool packages(ol_w *w, ol_js *j, ol_js dev, uint32_t *count, bool *truncated)
{
	if (!js_is(j, '[')) {
		return false;
	}
	if (js_is(j, ']')) {
		return true;
	}
	do {
		ol_slice key, name = {NULL, 0}, version = {NULL, 0};
		char nb[256], vb[128];
		size_t nl, vl, before = w->len;
		if (!js_is(j, '{')) {
			return false;
		}
		if (!js_is(j, '}')) {
			do {
				bool ok;
				if (!js_string(j, &key) || !js_is(j, ':')) {
					return false;
				}
				if (slice_eq(&key, "name") && js_peek(j, '"')) {
					ok = js_string(j, &name);
				} else if (slice_eq(&key, "version") && js_peek(j, '"')) {
					ok = js_string(j, &version);
				} else {
					ok = js_skip(j);
				}
				if (!ok) {
					return false;
				}
			} while (js_is(j, ','));
			if (!js_is(j, '}')) {
				return false;
			}
		}
		if (*truncated || name.p == NULL || version.p == NULL || (dev.p != NULL && is_dev(dev, &name))) {
			continue;
		}
		nl = plain(nb, sizeof(nb), &name);
		vl = plain(vb, sizeof(vb), &version);
		if (nl == 0 || vl == 0) {
			continue;
		}
		if (*count > 0) {
			OL_W_LIT(w, ",");
		}
		OL_W_LIT(w, "[");
		ol_w_strn(w, nb, nl);
		OL_W_LIT(w, ",");
		ol_w_strn(w, vb, vl);
		OL_W_LIT(w, "]");
		if (!w->ok) { /* as if it had not been tried */
			w->ok = true;
			w->len = before;
			*truncated = true;
			continue;
		}
		(*count)++;
	} while (js_is(j, ','));
	return js_is(j, ']');
}

bool ol_composer_list(ol_w *w, const char *json, size_t n, uint32_t *count, bool *truncated)
{
	ol_js j = {json, json + n}, list = {NULL, NULL}, dev = {NULL, NULL};
	bool ok;

	*count = 0;
	*truncated = false;
	if (js_peek(&j, '[')) { /* Composer 1 */
		list = j;
	} else {
		if (!js_is(&j, '{')) {
			return false;
		}
		if (js_is(&j, '}')) {
			return false;
		}
		do { /* the development packages are named behind the packages */
			ol_slice key;
			if (!js_string(&j, &key) || !js_is(&j, ':')) {
				return false;
			}
			if (slice_eq(&key, "packages") && js_peek(&j, '[')) {
				list = j;
			} else if (slice_eq(&key, "dev-package-names") && js_peek(&j, '[')) {
				dev = j;
				dev.p++;
			}
			if (!js_skip(&j)) {
				return false;
			}
		} while (js_is(&j, ','));
		if (!js_is(&j, '}') || list.p == NULL) {
			return false;
		}
	}
	OL_W_LIT(w, "[");
	if (w->cap == 0) {
		return false;
	}
	w->cap--; /* for the closing bracket */
	ok = w->ok && packages(w, &list, dev, count, truncated);
	w->cap++;
	OL_W_LIT(w, "]");
	return ok && w->ok;
}
