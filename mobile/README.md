# openlog mobile console

iOS and Android, one Flutter codebase: the on-call engineer's openlog in their
pocket. Design and phases: [docs/plan/11-mobile-console.md](../docs/plan/11-mobile-console.md).

Not to be confused with the **mobile SDKs** — `agents/swift`, `agents/kotlin`
and `agents/dart` — which send telemetry *from* someone's app *to* openlog and
implement [mobile-agent.md](../docs/contracts/mobile-agent.md). This reads an
openlog installation; it touches none of them.

## Same as the web

The two consoles are one product: same abilities, same answers, not the same layout. That includes setting things up; sensitive changes ask for the password first (D-181, D-198). What only one of the two can do, such as the cookie session of a browser, is listed in `.claude/skills/parity-check/parity-exceptions.txt` with the reason.

## What is here

| Path | What |
|---|---|
| `lib/src/api/schema.g.dart` | **Generated.** Data classes from `docs/contracts/openapi.yaml` |
| `tool/gen_api.dart` | The generator, and `--check` for CI |
| `lib/src/api/client.dart` | One installation over HTTP: address handling, bearer token, org header, errors |
| `lib/src/session.dart` | Which installation, which person, which organization — the only mutable state above the widgets |
| `lib/src/storage/token_store.dart` | The device token in Keychain / EncryptedSharedPreferences |
| `lib/src/list_controller.dart` | What every list screen does the same way when things go wrong |
| `lib/src/alerts.dart` | What is firing, and taking one of them |
| `lib/src/list_controller.dart`, `lib/src/ui/list_paging.dart` | Lists the server sorts and cuts: the sort control and "load more" |
| `lib/src/analytics.dart`, `lib/src/ui/rum_analytics.dart` | Product analytics, compared with the previous period |
| `lib/src/security.dart`, `lib/src/ui/security_*.dart` | Security findings, for admins and owners. Every text in them may be an attacker's, so it is drawn as plain text; only http(s) references open, through `url_launcher`. Reading one finding is audited, so nothing reloads it on a timer |
| `lib/src/step_up.dart`, `lib/src/ui/step_up_sheet.dart` | Proving again who holds the phone, before a sensitive change (D-181). `OpenlogClient` asks when the server answers `step_up_required` and sends the request again, so a screen needs nothing of its own for it |
| `lib/src/security_setup.dart`, `lib/src/ui/form_parts.dart`, `lib/src/secrets.dart` | Setting the security section up. Secrets go through `SecretField` and `OnceBox`, which cover the app in the app switcher; the native side is in `AppDelegate.swift` and `MainActivity.kt` |
| `lib/src/security_operations.dart`, `security_coverage_body.dart`, `exception_patterns_screen.dart`, `known_ports_screen.dart`, `security_log_body.dart`, `security_import_screen.dart` | Watching the watcher (D-185): coverage and the changes that weakened it, exceptions by pattern, known ports, the kept lines about logins, and the import. What is computed here is computed in `web/src/lib/security-operations.ts` too, and the tests of both use the same examples. |
| `lib/src/services.dart`, `logs.dart` | The other two lists |
| `lib/src/dashboards.dart`, `dashboard_document.dart`, `lib/src/ui/dashboard*.dart`, `widget_editor_screen.dart` | Dashboards (D-200): reading, building, sharing. Changes are made to the JSON document and saved whole, with the version that was read |
| `lib/src/oql_result.dart`, `oql_complete.dart`, `explorer_oql.dart`, `markdown.dart` | Ports of the web's `oql-result.ts`, `oql.ts`, `explorer-oql.ts` and `markdown.ts`, tested with the same examples |
| `lib/src/device.dart` | Handing over a file, and the name of the time zone; the native side is in `AppDelegate.swift` and `MainActivity.kt` |
| `lib/src/alert_rules.dart`, `monitor_forms.dart`, `integration_settings.dart`, `lib/src/ui/*_form_screen*.dart` | Writing alert rules, channels, routes, SLOs, job monitors, synthetic checks, cloud connections and integration settings (D-199). The first three hold what is sent and refused, without widgets, and mirror `web/src/lib/`. `ui/edit_page.dart` is the page and the fields they share |
| `lib/src/ui/` | Server address, sign in and sign up, the alerts list, the account drawer |
| `lib/l10n/` | `app_en.arb`, `app_tr.arb`, and what gen-l10n makes of them |
| `tool/check_l10n.dart` | Fails when the two dictionaries disagree |

```
flutter pub get
dart run tool/gen_api.dart        # regenerate after a contract change
dart run tool/gen_api.dart --check
dart run tool/check_l10n.dart
dart analyze --fatal-infos
dart format --output=none --set-exit-if-changed lib test tool
flutter test
```

`dart analyze`, not `flutter analyze`: the latter crashes on some setups with
`analysis server exited with code 64`. CI runs `dart analyze`.

## The generated schema, and why the generator is ours

The web app gets its types from the same contract (`npm run gen:api` →
`web/src/api/schema.gen.ts`) and `tsc` breaks when the contract moves. A store
build cannot be fixed in step with a deploy, so the phone needs that safety net
more than the browser does, not less.

Off-the-shelf generators were tried first and do not fit:

- **swagger_parser 1.45.0** crashes on this spec —
  `type 'List<Object?>' is not a subtype of type 'Map<String, dynamic>' in type cast`,
  0 files generated. The spec is OpenAPI **3.1** and uses `type: [string, "null"]`
  in 108 places; the parser reads `type` as a string.
- **openapi-generator**'s Dart targets want a JVM in this job and treat 3.1 as
  experimental.

Both would also emit all 278 endpoints when the app parses about ten. And a
generator that quietly falls back to `dynamic` on the constructs this spec is
full of would leave the CI guard claiming a safety it does not provide, which is
worse than having no guard at all.

So `tool/gen_api.dart` handles exactly what the spec uses — `$ref`, `oneOf` with
a null branch, `type: [x, "null"]`, inline objects, enums, arrays, maps,
`Timestamp` — and **fails loudly** on anything else. If it stops on a construct,
teach it the construct. Do not widen a field to `dynamic` to get past it.

Two decisions inside it are worth knowing:

- **An unknown enum value becomes `unknown` instead of throwing.** The server
  can be newer than the app in the store, so a role or a session kind added
  there must leave the app readable rather than taking down a screen that would
  otherwise have worked.
- **A required field that is missing or of the wrong type throws `ApiShapeError`
  naming its path** (`DeviceSession.me.organizations[0].name`). "Unexpected
  null" three screens later is how a contract break turns into a bug report
  about something unrelated.

Add a type by putting it in `schemaTargets` (named schemas) or `responseTargets`
(bodies declared inline on a path), then regenerating. Only what the app parses
is generated, so the file stays the size of the app's needs.

## A dashboard is the web's grid in one column

Widgets are drawn as the visualization they were given, all eight of them
(`lib/src/ui/oql_view.dart`), because the person who builds one on the phone has
to see what the web will show. The charts are `CustomPainter`s: lines, boxes and
arcs, without a charting package to license and upgrade.

The layout stays the web's twelve columns. The phone shows it in reading order
and changes it through three operations in `dashboard_document.dart`: trade
places with the neighbour, another size, a new widget at the bottom. A widget
that is not in the way never moves, which `test/dashboard_document_test.dart`
checks on random layouts.

## Severity colours are not themeable

`critical`, `warning` and `info` are spelled out as constants rather than taken
from the theme's container slots. Taking `warning` from `tertiaryContainer`
against this app's blue seed produced a magenta chip, which reads as a second
kind of critical. Severity is semantic the way an error colour is: it has to
mean the same thing at a glance in light and dark, which a generated palette
does not promise.

## Turkish and English, without a bridge from the web

The plan ([11-mobile-console.md](../docs/plan/11-mobile-console.md) §4.2) called
for generating these dictionaries from the web app's `en.ts`/`tr.ts` so the two
could not drift. That is not what is here, and the reason is a measurement: the
web dictionaries are **4985 lines**, and this app shows about 56 strings.
Generating from them would carry thousands of keys no screen reads, to protect
against drift in a handful.

So the ARB files are the app's own, and where a string exists on both sides the
web's wording is used verbatim — "openlog'a giriş yap", "E-posta veya parola
hatalı." — so the two products speak the same Turkish. The risk that is real,
a key translated in one language and not the other, is caught directly:
`tool/check_l10n.dart` fails when the key sets differ, and when the same key
uses different placeholders in the two files (`{min}` against `{sayi}` throws
on the one screen that formats it). gen-l10n only warns and falls back to
English, which is a Turkish screen with English words on it that a user finds
before CI does.

Revisit this when the app grows into screens the web already has — alerts,
services, logs. The overlap will be larger there than it is for a sign-in form.

## Errors are the one shape the contract cannot promise

`client.dart` parses error bodies tolerantly, on purpose. A 502 can come from a
proxy as an HTML page and a captive portal can answer anything at all, so a
strict generated reader is the wrong tool there: `ApiException` carries
openlog's `code` and `message` when the body is an openlog error and a plain
description of the status when it is not. `ApiUnreachable` is kept separate
because what to tell the person differs — check the address, not your password.

## The address

`defaultBaseUrl` is `https://apm.resoft.org`, the hosted installation, and it is
a pre-filled box rather than a requirement. It is compiled in, so moving that
domain would strand installed copies; the app therefore assumes nothing else
about it — no certificate pinning, no code path of its own — and the field stays
editable. To the app, the hosted installation is a self-hosted one with the box
already filled in.

## What is not verified here

CI runs the tests on Linux. It does **not** build for iOS or Android, so the
native side of `flutter_secure_storage` — Keychain entitlements, the Android
`minSdk`, the CocoaPods deployment target — is not exercised there. Both were
built by hand and installed once: `flutter build apk --debug`, and an iOS debug
build signed and installed on a device.

## iCloud breaks both builds, in two different ways

This repository lives in iCloud Drive, and nothing about that is visible to git
or to CI — both stay green while the local build fails.

**Android:** iCloud makes `<name> 2` copies of files *and directories*. Gradle
refuses one of them with `Invalid resource directory name` on something like
`mipmap-hdpi 2`. Delete every `<name> 2` whose original still exists, then build
again.

**iOS:** iCloud puts `com.apple.FinderInfo` and `com.apple.fileprovider.fpfs#P`
on directories it manages, and `codesign` refuses them with

```
resource fork, Finder information, or similar detritus not allowed
```

which it reports against `Flutter.framework` rather than against iCloud. The
signing identity is fine — stripping the attributes by hand and signing the same
file succeeds. The durable fix is to keep the build output out of iCloud:

```
rm -rf build && ln -s ~/.openlog-mobile-build build && mkdir -p ~/.openlog-mobile-build
```

`build/` is gitignored, so the symlink is invisible to git and to everyone whose
checkout is somewhere sane.

## Releases

The server cuts a release on every push to master. A store build cannot, so this
app gets its own version scheme and its own workflow rather than riding that one
([11-mobile-console.md](../docs/plan/11-mobile-console.md) §7). Not set up yet.
