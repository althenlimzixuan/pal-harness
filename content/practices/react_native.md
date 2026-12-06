# React Native Practices (Expo)

## Tech Stack

| Concern | Library |
|---|---|
| Framework | React Native + Expo (managed workflow) |
| Navigation | Expo Router (file-based) |
| Styling | NativeWind (Tailwind on RN) |
| Server state | TanStack Query v5 |
| Client state | Zustand |
| Forms | React Hook Form + Zod |
| Token storage | `expo-secure-store` |
| Local storage | `react-native-mmkv` (non-sensitive fast KV) |
| Images | `expo-image` |
| Push notifications | `expo-notifications` (abstracts FCM + APNs) |
| Biometric auth | `expo-local-authentication` |
| OTA updates | `expo-updates` |
| Build & submit | EAS Build + EAS Submit |
| Unit testing | Jest + React Native Testing Library |
| E2E testing | Maestro |

## Project Structure

```
app/
  (auth)/                   # unauthenticated screens
    login.tsx
    register.tsx
    _layout.tsx
  (tabs)/                   # main tab navigation
    index.tsx               # home tab
    explore/
      index.tsx
      [id].tsx              # dynamic route — same pattern as Next.js
    profile.tsx
    _layout.tsx             # tab bar config
  _layout.tsx               # root layout — auth guard, providers
  +not-found.tsx            # 404 equivalent
components/
  ui/                       # base components (NativeWind styled)
  [feature]/                # feature-specific components
lib/
  api/                      # typed fetch wrappers — same pattern as web
  auth.ts                   # token management (SecureStore read/write)
  validations/              # Zod schemas — shared with web where possible
  utils.ts                  # shared utilities
hooks/                      # custom hooks (useX pattern)
store/                      # Zustand stores
types/
  api.ts                    # API response types — aligned with Go API contract
constants/                  # colours, spacing, config values
```

## Navigation (Expo Router)

Same file-based mental model as Next.js App Router:

| Next.js | Expo Router | Purpose |
|---|---|---|
| `app/(auth)/login/page.tsx` | `app/(auth)/login.tsx` | Route group |
| `app/[id]/page.tsx` | `app/[id].tsx` | Dynamic route |
| `layout.tsx` | `_layout.tsx` | Layout / navigator config |
| `loading.tsx` | Suspense boundary | Loading state |
| `not-found.tsx` | `+not-found.tsx` | 404 |

- Use `<Link>` from `expo-router` for navigation (not `navigation.navigate`)
- Typed routes enabled in `app.config.ts` — `href` props are type-safe
- Deep links and universal links handled automatically by Expo Router
- Auth guard in root `_layout.tsx` — redirect to `/(auth)/login` if no session

## Styling (NativeWind)

Same Tailwind class names as the web project — shared design language:

```tsx
<View className="flex-1 bg-white px-4 py-6">
  <Text className="text-xl font-semibold text-gray-900">Hello</Text>
</View>
```

- Configure `tailwind.config.js` aligned with web project's config (shared tokens)
- Platform variants: `ios:pt-12 android:pt-8` for platform-specific overrides
- `styled()` wrapper for third-party components that don't accept `className`
- Never mix NativeWind `className` with `StyleSheet.create` on the same component

## Authentication

- JWT tokens stored in `expo-secure-store` — hardware-backed, encrypted at rest
- **Never AsyncStorage for tokens or any sensitive data**
- Access token + expiry stored; refresh token stored separately
- On app foreground (`AppState` change): check expiry, refresh if within 60s
- On 401 from API: refresh once, retry request, then redirect to login
- Biometric unlock via `expo-local-authentication` as optional layer over token retrieval

```typescript
// lib/auth.ts — token helpers
export const saveTokens = async (access: string, refresh: string) => {
  await SecureStore.setItemAsync('access_token', access)
  await SecureStore.setItemAsync('refresh_token', refresh)
}
export const getAccessToken = () => SecureStore.getItemAsync('access_token')
```

## State Management

Same pattern as web — TanStack Query for server state, Zustand for client state:

- TanStack Query persisted to MMKV via `createSyncStoragePersister` — enables offline data
- Zustand stores for UI state: `useUIStore` (loading overlays, modals), `useAuthStore` (user session)
- Background refetch on app foreground via `focusManager.setEventListener`

```typescript
// Refetch queries when app comes to foreground
focusManager.setEventListener((handleFocus) => {
  const sub = AppState.addEventListener('change', (state) => {
    handleFocus(state === 'active')
  })
  return () => sub.remove()
})
```

## Forms

Same React Hook Form + Zod pattern as web. Zod schemas shared across web and mobile where possible:

```typescript
// validations/trip.ts — usable in both web and mobile
export const createTripSchema = z.object({
  title: z.string().min(1).max(100),
  startDate: z.string().datetime(),
})
```

- Use `Controller` from React Hook Form for RN inputs (not `register` — RN has no DOM refs)
- Inline validation errors displayed below each field
- Disable submit button while `formState.isSubmitting`

## API Client

Same typed wrapper pattern as web (`lib/api/`). Platform difference: inject auth header from SecureStore:

```typescript
const apiFetch = async (path: string, options?: RequestInit) => {
  const token = await getAccessToken()
  return fetch(`${process.env.EXPO_PUBLIC_API_URL}${path}`, {
    ...options,
    headers: { Authorization: `Bearer ${token}`, ...options?.headers },
  })
}
```

- `EXPO_PUBLIC_*` prefix for env vars accessible in JS bundle (not secret)
- Secrets (API keys, internal config) go in EAS environment variables, accessed server-side only

## Performance Defaults

- `FlashList` (Shopify) for all scrollable lists — never `FlatList` for lists > 50 items
- `expo-image` for all images — never RN `Image`. Handles caching, progressive loading
- `useMemo` / `useCallback` / `React.memo` only after profiling — not pre-emptively
- Hermes engine is on by default in Expo SDK 50+ — do not disable
- Avoid heavy computation on the JS thread — use `expo-task-manager` for background work

## Push Notifications

- Register Expo Push Token on login, store in user profile on API
- Deregister (or mark inactive) token on logout
- Handle three notification states:

| State | Handler |
|---|---|
| Foreground | `Notifications.addNotificationReceivedListener` |
| Background tap | `Notifications.addNotificationResponseReceivedListener` |
| Killed state | Check `Notifications.getLastNotificationResponseAsync` on launch |

- Never assume notifications are enabled — always check permissions before registering

## First-run permissions

Android 13 and later (and `getPermissionsAsync` on it) can report a permission the app never asked for
as `denied`, the same as one the user refused. So:

- **Keep an asked flag.** When the app first shows a permission prompt it stores
  `permission.<name>.asked` (SecureStore or AsyncStorage). `denied` with no asked flag means "not asked
  yet": the app asks. `denied` with the flag and `canAskAgain` false means blocked: the app shows an
  **Open Settings** button (`Linking.openSettings()`), never a prompt that cannot appear.
- **Read it again on return.** The permission is read on every `AppState` change to `active`, so a
  change made in Settings shows as soon as the user comes back.
- **Test every path before sign-off.** A feature that asks for a permission has test-script steps for
  the first run on a fresh install (the prompt shows), allowed from Settings (blocked first, then
  allowed in Settings, back to the app) and blocked from Settings (allowed first, then blocked in
  Settings, back to the app), each run on a phone or emulator before the sign-off PR
  (`templates/spec.md`, **Test script:**).

## Build & Deploy (EAS)

```bash
eas build --platform all --profile preview   # internal testing build
eas build --platform all --profile production # store submission build
eas submit --platform ios                     # submit to App Store
eas submit --platform android                 # submit to Play Store
eas update --branch production               # OTA JS-only update (no store review)
```

- `app.config.ts` (not `app.json`) for dynamic config — reads from `process.env`
- Three EAS build profiles: `development` (dev client), `preview` (internal), `production` (store)
- OTA updates for JS changes. Native changes (new native modules, permissions) always require a full build
- Bundle IDs: `com.<company>.<product>` for iOS, same for Android package name
- **App version:** every phase that changes the app bumps the app version (`version`, and the
  build number EAS does not set itself) in a plan task, the runbook's release step, whatever the
  flow overrides. A shipped build without a bump cannot be told apart from the last one.
- **Native dependencies:** a task that adds or upgrades a native dependency records the resolved
  versions of the shared libraries it pulls in (for Android, `./gradlew :app:dependencies` filtered
  by the library, such as `androidx.credentials`), against the existing native modules. A
  mismatch is a major plan finding: every test can pass while the device breaks.

## Native builds on Windows

- A local Android build builds arm64 only and runs at low process priority, through Gradle's own
  flag (it covers the Gradle daemon and its children, from any shell):
  - `cd android && ./gradlew assembleDebug -PreactNativeArchitectures=arm64-v8a --priority=low`;
  - or `npx expo run:android` with `ORG_GRADLE_PROJECT_reactNativeArchitectures=arm64-v8a` set and
    `org.gradle.priority=low` in the user-level `%USERPROFILE%\.gradle\gradle.properties`
    (`GRADLE_USER_HOME`, which `expo prebuild --clean` never regenerates); never pass `--all-arch`.
- All-ABI builds are for EAS only, never local: the first local all-ABI build took 31 minutes and
  flooded the owner's PC.

## TypeScript

- Strict mode on
- Expo Router provides typed `href` — use `Href` type from `expo-router`
- `EXPO_PUBLIC_*` env vars typed via `env.d.ts`
- No `any` — use `unknown` and narrow, or Zod for external data

## Testing

- **Unit**: Jest + React Native Testing Library, its setup file setting `asyncUtilTimeout` for CI (`testing.md`, **CI-scaled waits**). Same fixture pattern: `tests/unit_test/{use_case}.json`
- **API mocking**: MSW with `msw/native` adapter — same mocks as web where API surface is shared
- **E2E**: Maestro — YAML flow files in `tests/e2e/`. Test critical journeys on simulator + real device
- Never test navigation internals — test that the correct screen content appears
- `jest.config.js` uses `jest-expo` preset
- Jest shims for native modules export only what the native module exports, with a parity test
  (`testing.md`, Next.js / React-Specific)
- Lint and format through the repo's scripts (`npm run lint`, `npm run format`), never a bare
  `npx prettier` (`workflow.md`, **Check before every push**)
- Type check through `npm run typecheck`, never a bare `tsc --noEmit` or `npx tsc`: with project
  references (an app and a test `tsconfig`) the script is `"typecheck": "tsc -b"`, else
  `"typecheck": "tsc --noEmit"`, so the test files are checked as CI checks them

```yaml
# tests/e2e/create_trip.yaml — Maestro flow
appId: com.company.etp
---
- launchApp
- tapOn: "Create Trip"
- inputText:
    id: "trip-title-input"
    text: "Tokyo 2025"
- tapOn: "Save"
- assertVisible: "Tokyo 2025"
```

## Device testing

- Start Metro for device tests with file watching: `env -u CI npx expo start` (Git Bash), never
  `CI=1` or `--non-interactive`, so a file added in a fix round bundles without a restart; `env -u CI`
  drops a `CI` the session inherits, which turns watching off (plain `npx expo start` keeps it). This holds in every fix round and
  every restart, not only the first start.
- **The app id and the phones come from the repo**, read fresh for each test, never from session notes,
  memory or an earlier message (a stale note once gave an old id): the app id from the app config,
  `npx expo config --type public --json` in the mobile component with the variant's env
  (`APP_VARIANT=development`), field `android.package`; the phones from `doc/devices.yaml` and
  `pal-harness adb` below (the saved address, else mDNS). The pre-flight names each value with its source.
- Never run `adb disconnect` or `adb kill-server`, and never toggle the phone's wireless debugging yourself
  (asking the owner to turn it back on, as `pal-harness adb` words it, is fine).
- **A fresh app for each test.** The staging-test pre-flight clears the app's data on each phone with
  `adb -s <serial> shell pm clear <package>` (never the bare `adb shell pm clear <package>`, which
  names no phone). Auto mode blocks it unless the SSOT repo's committed `.claude/settings.json`
  allows exactly that command; the committed file, because a worktree set never sees
  `settings.local.json`. For
  each package (production and development variants) and each serial in `doc/devices.yaml`,
  `permissions.allow` holds:

  ```json
  "Bash(adb -s R5CX123 shell pm clear com.example.app)",
  "Bash(adb -s R5CX123 shell am force-stop com.example.app)",
  "Bash(adb -s R5CX123 reverse tcp:8081 tcp:8081)",
  "Bash(adb connect:*)",
  "Bash(adb devices)"
  ```

  `pal-harness adb allow --package <id>... --write` writes them: for each device in
  `doc/devices.yaml` with a serial, each package and each port in its `ports:`, plus `adb connect`
  and `adb devices` once; it keeps every other line and key of the file, and prints the lines
  without `--write`. A device with no serial is named as skipped.

  The first device test of a session (a device-check task, or the staging-test pre-flight) runs
  `pal-harness adb allow` first. When a line is missing, the session asks once, in that first message,
  with the exact lines; on the owner's yes it runs it with `--write` and commits the file with the
  phase's docs. Then
  `adb -s <serial> shell pm clear <package>` and `adb -s <serial> shell am force-stop <package>` run
  as listed, never asked again mid-test. A project that cannot allow them ships a debug-only reset
  in the app (a hidden developer action that clears its storage) and the pre-flight uses that.
- **Screenshots before sign-off.** A phase that changed a screen takes each changed screen's picture
  on the Android emulator (or a test phone from `doc/devices.yaml`) before the reviewers, so the
  look is checked before the owner's test and Codex's UI review runs (LFPV phase 020 skipped both):
  1. The development variant with the spec's sample data (its **QA seeds**), on each changed screen
     in light and dark: `pal-harness screens --serial <id> --out <set>/specs/NNN-slug/screens`. It reads
     `doc/screens.yaml` (`package:` the development variant's id; `screens:` each `name` and the
     deep `link` that opens it, `xapp://settings`), sets `adb -s <serial> shell cmd uimode night no`
     (or `yes`), opens each link, runs `adb -s <serial> exec-out screencap -p`, writes
     `<screen>-<theme>.png` and sets the theme back. The first phase that changes a screen adds the
     list; a changed screen missing from it is added in that phase.
  2. Read each PNG before going on. The command refuses a blank or black one (the protection below)
     and exits 1 naming it: retake it on the development variant; it is never committed.
  3. No emulator: start one (`emulator -avd <name>`, or create it with `avdmanager`) rather than
     skip. A skip needs the owner's OK and is one line in the sign-off PR.
- **Largest font and other languages.** The first task that builds or restyles shared UI parts (the plan's
  **Largest font:** line) checks them on a phone, in that task, so a text break is fixed before screens are
  built on them (Lim Family Password Vault phase 022 found them late and needed a four-fix workflow):
  1. `adb -s <serial> shell settings get system font_scale` (note the owner's value).
  2. `adb -s <serial> shell am force-stop <package>`, then
     `adb -s <serial> shell settings put system font_scale <largest>`: the phone's largest setting (2.0 on
     Android 14 and later). Force-stop first: a font change while an app with a lock is open relocks it.
  3. Set each language the app ships through the app's own setting, or
     `adb -s <serial> shell cmd locale set-app-locales <package> --locales <tag>` (Android 13 and later).
  4. Open the app (unlock it with the test PIN), take `pal-harness screens --serial <id> --out <dir>` and
     save them as `task-K-<name>-large.png` and `task-K-<name>-<lang>-large.png`; read each one.
  5. Restore the language, force-stop, and put the owner's `font_scale` back.
- **The build under test.** Before any owner phone test, `pal-harness adb --package <id>` prints each
  phone's installed build: `build: <phone> debuggable|release <versionName> (<versionCode>), installed
  <time>`, or `not installed` (exit 1). Then the session proves the phone loads the code under test:
  1. A debuggable build: reload the app and see Metro's log show that phone's bundle request after
     the reload. The line ends `loads Metro`.
  2. A release build: it runs an embedded bundle or an update. Publish the phase's update to the
     channel the build reads (`eas update`, or the local update server the project uses), restart the
     app and read its update ID (the app's about screen, or `adb logcat` for `expo-updates`). The line
     ends `loads update <id>`.
  3. A build that cannot load it (another native fingerprint, `npx @expo/fingerprint` against the
     build's; another package; older than the phase's native change): install the phase's build, or
     tell the owner which build to install, before "ready for your test". Never hand over a phone
     running an old build (LFPV phase 014: about 40 minutes and a retest).
- **Screen-capture protection.** An app that blocks screen capture (FLAG_SECURE, or
  `usePreventScreenCapture`) shows black screenshots.
  1. Read its screens with `adb -s <serial> shell uiautomator dump /sdcard/ui.xml`, then
     `adb -s <serial> pull /sdcard/ui.xml`. The screen's text, with the server or phone log, is the
     step's evidence, and the QA or device-check summary row says `screen text: uiautomator`.
  2. The development variant (`APP_VARIANT=development`) leaves the protection off by a build-time
     flag, so the device check can screenshot it; a test proves the production variant keeps it on.
  3. The unlock-free route: the development variant also accepts a test PIN, typed by the session
     with `adb -s <serial> shell input text <pin>` in place of a fingerprint. A build-time flag the
     production build cannot set guards it, and a test proves the production build refuses it. The
     unlock is never skipped, and the test PIN is never a real secret. A project adds the flag and
     the PIN in a plan task the first time a device check needs them.
- The test devices are listed in `doc/devices.yaml`: names and addresses only, no pairing codes.

  ```yaml
  ports: [8081, 8080]               # adb reverse on each device: Metro, and the local API
  devices:
    - name: Samsung A26             # what the owner calls it
      role: primary                 # primary, or second-user: the phone of a second test account
      serial: R5CX123               # adb's USB serial (also inside the wireless mDNS name)
      wireless: 192.168.1.23:41234  # last known address for adb connect
    - name: Pixel 6
      role: second-user
      wireless: 192.168.1.40:39000
  ```

- Bring them up with `pal-harness adb` (run as `.pal-harness/practices/ssot_standard.md` says) before a device test, after an
  owner gap and when the link drops. For each device it keeps one already attached, else connects at
  the saved address, else at the address `adb mdns services` finds now; then it sets `adb reverse` for
  each port. It prints one line per device. Save a new address it prints in `doc/devices.yaml` with
  the phase's docs.
  - Exit 1 names each device that is not ready and the request to send the owner. A phone that no mDNS
    service advertises (Wireless debugging is off, or the phone is asleep or off this Wi-Fi) gets "on
    <name>, turn on Settings → Developer options → Wireless debugging (same Wi-Fi as this PC); no code
    needed". An advertised phone that still refuses gets the pairing request ("on <name>, open
    Settings → Developer options → Wireless debugging → Pair device with pairing code, and send me
    the code and the port"). Pair with `adb pair <ip>:<port> <code>`, then run it again.
  - **A phone that drops mid-phase.** Run `pal-harness adb`, never a hand `adb connect` or `adb reverse`.
    When it is not ready, send its request once, go on with work that needs no phone, and run
    `pal-harness adb --wait 9m` (it re-checks every 15 s, Bash timeout 600000 ms) at each task boundary;
    the first ready run does the deferred phone checks, and the log names them. Never wait for the owner
    to say the phone is back (Lim Family Password Vault phase 022 lost about a day). Owner advice, not a
    gate: Wireless debugging turns itself off, so during a device half keep the phone on a charger with
    Developer options → Stay awake on, or on USB.
  - Exit 2 (no `doc/devices.yaml` yet, or no `adb`): reconnect once (`adb connect <ip>:<port>`) from
  the device details saved in the project's docs (if none are saved, ask the owner), and write
  `doc/devices.yaml` from them. If that fails, stop and ask the owner, giving the device name and what you tried.
- A test script that needs two accounts names the device each account uses.

## Key Differences from Web

| Concern | Next.js Web | React Native |
|---|---|---|
| Routing | `app/page.tsx` | `app/screen.tsx` (Expo Router) |
| Styling | Tailwind `className` | NativeWind `className` |
| Token storage | `httpOnly` cookie | `expo-secure-store` |
| Data persistence | Browser cache | MMKV + TanStack Query persist |
| Images | `next/image` | `expo-image` |
| Forms | `register()` | `Controller` |
| E2E | Playwright | Maestro |
| Deploy | Vercel | EAS Build + EAS Submit |
