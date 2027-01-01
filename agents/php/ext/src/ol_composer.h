/*
 * openlog PHP agent: reads Composer's vendor/composer/installed.json without any PHP/Zend dependency (see ol_text.h).
 * SPDX-License-Identifier: Apache-2.0
 */
#ifndef OL_COMPOSER_H
#define OL_COMPOSER_H

#include "ol_text.h"

/*
 * Writes the installed packages as [["vendor/name","1.2.3"],...] and returns how many there are. Packages that only
 * development needs are left out. truncated is set when w had no room for all. false: this is not such a file; w then
 * holds an unfinished array.
 */
bool ol_composer_list(ol_w *w, const char *json, size_t n, uint32_t *count, bool *truncated);

#endif
