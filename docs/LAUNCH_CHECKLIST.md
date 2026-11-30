# Ode Launch Checklist

Everything left to set up before (and right after) publishing to the App Store and Play Store.
Status as of 2026-06-10, following the full codebase audit (all tests passing, `go vet` clean,
TypeScript clean on mobile + therapist portal).

**Per-platform execution lists (added 2026-07-20, re-verified against the codebase):**
- `docs/IOS_LAUNCH_CHECKLIST.md` — App Store, step by step
- `docs/PLAYSTORE_LAUNCH_CHECKLIST.md` — Play Store, step by step

Legend: 🔴 blocker (store rejection or broken feature) · 🟡 should-do before launch · 🟢 fast follow

---

## 1. Payments 🔴

**Decision made + implemented 2026-07-13: In-App Purchases on both stores; Stripe removed.**
Plan passes are consumable IAP products purchased via `expo-iap` on-device and verified
server-side (`backend/internal/services/iap.go`: Apple `verifyReceipt`, Google Play
Developer API). The mobile finishes (consumes) a transaction only after the backend
grants the plan, so interrupted flows are re-delivered by the store.

Left to do (needs your store accounts):

- [ ] **Create the 4 IAP products** in App Store Connect and the Play Console, as
      *consumable* products with these exact IDs (they must match
      `backend/internal/services/iap.go` and `mobile/src/services/iap.ts`):
      `com.talktoode.app.plus.monthly`, `com.talktoode.app.plus.annual`,
      `com.talktoode.app.pro.monthly`, `com.talktoode.app.pro.annual`.
      List prices per docs/PRICING.md.
- [ ] **Set backend env on Railway (API process):** `APPLE_SHARED_SECRET` (App Store
      Connect → App → App Information → App-Specific Shared Secret) and
      `GOOGLE_PLAY_CREDENTIALS_JSON` (service account with Play Console access —
      Monetization → "View financial data" permission; can reuse the FCM service
      account if granted). Optional: `GOOGLE_PLAY_PACKAGE_NAME` (defaults to
      `com.talktoode.app`). While unset, `/billing/upgrade` grants plans WITHOUT
      verification (dev stub) — do not launch without these.
- [ ] **Set `IAP_SANDBOX_ALLOWED_EMAILS`** on the API to the App Review demo account (§2d)
      and any internal testers. Since 2026-10-19 sandbox / TestFlight / Play license-tester
      purchases are refused (402) for every other account, so App Review purchases fail
      without this. Purchases must come from bundle `com.talktoode.app` (`APPLE_BUNDLE_ID`).
- [ ] **Rebuild both apps** (`eas build`) — `expo-iap` is a native module; purchases do
      not work in Expo Go or via OTA update.
- [ ] **Test end-to-end** with sandbox testers (App Store sandbox account / Play
      internal-testing license testers): buy Plus monthly, verify `payments` row
      (store, product_id, transaction_id) and `plan_expires_at` ≈ +30 days; kill the
      app between purchase and grant and confirm the store re-delivers.
- [x] **Therapy pay-per-use billing.** ✅ Code done 2026-10-23: prepaid session credits
      bought as consumable IAPs (`POST /billing/therapy-credits`, same store verification,
      replay protection and account binding as plan passes; migration 000047), spent
      atomically by `POST /therapy/sessions`; the mobile pricing screen sells them again.
- [ ] **Create the 2 therapy-session products** in App Store Connect and the Play Console
      as *consumable* products: `com.talktoode.app.therapy.single` (standalone, ₹499 /
      $7.99 / €7.99) and `com.talktoode.app.therapy.member` (Pro member price, ₹299 /
      $4.99 / €4.99). IDs must match `IAPTherapyCatalog` in `backend/internal/services/iap.go`
      and `mobile/src/services/iap.ts`. Then rebuild (`eas build`) and sandbox-test: buy a
      session, confirm a `payments` row with plan `therapy`, `users.therapy_credits` +1 and a
      `therapy_credit_ledger` row; start a paid session and confirm the credit is spent.
- [ ] Enroll in the App Store Small Business Program + Play 15% tier (docs/PRICING.md).

### Billing integrity & subscription compliance (found 2026-06-10 audit)

- [x] **Fix `POST /billing/upgrade` trusting the client.** ✅ Done 2026-06-10 (Stripe),
      re-implemented for IAP 2026-07-13: the endpoint requires platform + product_id +
      purchase_token, verifies the purchase with the store server-side, and each store
      transaction grants a plan exactly once (`payments` table, unique transaction_id,
      migrations 000026/000035). B2B is no longer self-serve in production.
- [x] **Enforce `plan_expires_at`.** ✅ Done: `User.EffectivePlan()` added; all plan-gating call
      sites (mood history, reviews, export, share, entries quota, therapy billing) and
      `GET /billing/plan` now treat an expired plan as `free`.
- [x] **Set plan expiry server-side.** ✅ Done: expiry is always `now + 30 days`, computed by the
      backend; the client field is no longer accepted.
- [x] **Fix the false auto-renewal disclosure.** ✅ Done: upgrade screen copy now states
      "One-time payment … Each purchase is a 30-day pass. It does not auto-renew"; Settings shows
      "Active until <date> · does not auto-renew"; the "renews monthly" banner is gone.
- [x] **Cancellation path.** ✅ Resolved by the 30-day-pass model: there is no recurring charge to
      cancel. NOTE: if/when payments move to IAP subscriptions, the OS manage-subscription link
      becomes mandatory again.
- [x] **"Charged but plan not set" recovery.** ✅ Resolved by the IAP flow 2026-07-13: the
      mobile finishes (consumes) the store transaction only AFTER `/billing/upgrade`
      succeeds, so if the app dies mid-flow the store re-delivers the unfinished purchase
      on next launch and the upgrade can be retried with the same transaction. Optional
      hardening later: App Store Server Notifications / Play RTDN for refunds.

## 2. Store compliance 🔴

- [x] ✅ **Privacy policy hosted** at https://dreamlog-48f94.web.app/privacy and /terms
      (`dreamlog.app` itself isn't DNS-pointed at Firebase Hosting yet - use the *.web.app
      URL for store submission now, repoint later). Settings screen links updated to match.
- [ ] **Fill the Play Console Data Safety form** (audio collected, transcripts stored,
      health data, account deletion available).
- [ ] **Fill Apple's App Privacy "nutrition label"** (data linked to user: audio → transcripts,
      email, health & fitness).
- [ ] **Prepare App Review notes** for the mental-health surface: explain the two-stage crisis
      detection, the "AI-assisted reflection, not therapy" positioning, in-app crisis resources
      (Settings → Get help now), and provide a demo account with seeded data.
- [ ] Store listing assets: screenshots (6.7" + 5.5" iOS, phone + tablet Android), feature
      graphic, app description, keywords, support URL/email (talktoode.dev@gmail.com is already
      referenced in-app — make sure the inbox exists).

## 2b. iOS launch readiness 🔴 (added 2026-06-11)

Same codebase ships to both stores — there is no separate iOS app. `eas build --platform ios`
produces the iOS binary from the same code. The items below are the iOS-only setup.

### Done in code (2026-06-11)

- [x] **Sign in with Apple** (Guideline 4.8 — mandatory because Google Sign-In is offered).
      `expo-apple-authentication` installed, native Apple button on the auth screen (iOS only),
      signs in via Supabase `signInWithIdToken(provider: 'apple')`. `ios.usesAppleSignIn` set.
- [x] **`ITSAppUsesNonExemptEncryption: false`** in `app.json` — skips the export-compliance
      question on every App Store submission.
- [x] **iOS static frameworks** via `expo-build-properties` (required by React Native Firebase).
- [x] **`eas.json` `development` profile** now points at the Railway backend instead of
      `localhost` (unreachable from a physical phone). For a local backend, set
      `EXPO_PUBLIC_API_URL` in `mobile/.env` to your PC's LAN IP — the dev client reads env
      from Metro, not from the build profile.

### Left to do (requires your accounts)

- [ ] **Enroll in the Apple Developer Program** ($99/year) — do this first, approval can take
      1–2 days. Everything below needs it.
- [ ] **Supabase: enable the Apple provider** (Dashboard → Authentication → Providers → Apple,
      bundle ID `com.talktoode.app` in "Client IDs"; no Services ID or secret key needed for
      native app sign-in). Without this, the new Apple button returns an error.
- [ ] **Firebase: add an iOS app** (bundle `com.talktoode.app`) and download
      `GoogleService-Info.plist` → save as `mobile/GoogleService-Info.plist` and add
      `"googleServicesFile": "./GoogleService-Info.plist"` under `ios` in `app.json`.
      ⚠️ iOS EAS builds will FAIL until this file exists (the RN Firebase plugin requires it).
      Android builds are unaffected.
- [ ] **APNs key**: Apple Developer portal → Keys → create an APNs key → upload to Firebase
      project settings → Cloud Messaging. Without it, FCM cannot deliver to iOS devices.
- [x] **Google Sign-In on iOS**: ✅ the iOS OAuth client's `iosUrlScheme` is set in `app.json`
      (commit acd2d00). Google login runs through Supabase in a browser, so nothing more is needed
      (just confirm `…/auth/callback` is in Supabase's Redirect URLs).
- [ ] **Apple IAP** — see section 1. Code is done (`expo-iap` + server verification);
      what remains here is creating the products in App Store Connect and setting
      `APPLE_SHARED_SECRET` on the backend.
- [ ] **Device testing without a Mac**: `eas device:create` (registers your iPhone's UDID), then
      `eas build --profile development --platform ios`, install via the EAS link, run
      `npx expo start` and connect over Wi-Fi. For release validation:
      `eas build --profile production --platform ios` + `eas submit --platform ios` → TestFlight.

## 2c. Push notifications — fixed in code, needs env + verification (added 2026-06-11)

Push was silently dead on **both** platforms: the mobile app never fetched/registered an FCM
token, and the backend's `fcm.go` OAuth exchange was a stub that always errored. Both fixed:

- [x] Backend: `getAccessToken` now uses `golang.org/x/oauth2/google` with a cached,
      auto-refreshing TokenSource (+ unit tests in `fcm_test.go`).
- [x] Mobile: `@react-native-firebase/app` + `messaging` installed; `src/services/push.ts`
      requests permission (incl. Android 13 `POST_NOTIFICATIONS`), fetches the FCM token,
      calls `POST /devices`, and re-registers on token refresh. Wired into `app/_layout.tsx`
      on auth — fail-silent, never blocks startup.

Remaining:

- [ ] Set `FCM_CREDENTIALS_JSON` (service-account JSON content) + `FCM_PROJECT_ID` on Railway
      (API **and** worker process — the nudge scheduler runs in the worker).
- [ ] Rebuild the Android app (`eas build --profile preview --platform android`) — push needs
      the new native modules; an OTA/JS update is not enough. Expo Go will not work for push.
- [ ] **Test (quick)**: Firebase console → Messaging → "Send test message" → paste the device
      token. To see the token, check the `user_devices` table after logging in on the new build
      (`make db-psql` → `SELECT * FROM user_devices;` — or query the production DB).
- [ ] **Test (end-to-end)**: record an entry → a row appears in `nudges` scheduled for tomorrow
      8 AM → `UPDATE nudges SET scheduled_at = NOW() WHERE id = '<id>';` → within 60s the worker
      sends it (watch worker logs; row flips to `status='sent'`).
- [ ] iOS push works only after the APNs key + `GoogleService-Info.plist` steps in section 2b.

## 2d. Demo / tester account (added 2026-06-11)

For App Review notes and human testers. Created in the production Supabase project:

```
Email:    bharatbanthia2207+tester@gmail.com
Password: (in the team password manager - ODE_QA_PASSWORD in CI / EAS secrets; never commit it)
```

- [x] **Activate it**: ✅ confirmed (verified in Supabase 2026-11-25; last sign-in 2026-10-14).
- [x] **Seed it with data** before App Review: ✅ verified 2026-11-25 - 12 entries (9 with
      reflections, 1 crisis example), 2 follow-ups, 1 therapy session, 1 weekly review, Pro plan
      until 2027-08-03. Its terms of service are not yet accepted, so the first login shows the
      accept-terms screen; mention that in the review notes.
- [ ] Housekeeping: an earlier orphan account `dreamlog.tester01@gmail.com` (unconfirmed) can
      be deleted from the Supabase users list.
- [ ] **Rotate the demo password now** (Supabase → Authentication → Users). The old one was
      committed to the repo and shipped in the therapist portal bundle ("Click to enter the
      portal"), both removed 2026-10-19 - it is still in git history, so treat it as public. Store
      the new one only in the password manager, CI (`ODE_QA_PASSWORD`) and App Review notes.

## 3. Production environment verification 🟡

Backend on Railway (`https://dreamlog-production-f9e2.up.railway.app`):

- [ ] 🔴 **Deploy only tested commits (N1).** Railway's GitHub integration deploys every push
      to the branch it watches, in parallel with CI. Since 2026-10-20 the Deploy workflow's
      `promote-production` job fast-forwards a `production` branch to a commit only after the
      Test workflow passed on it. In Railway, set **both** the API and worker services'
      source branch to `production` (service → Settings → Source). Alternatively keep `main`
      and enable "Wait for CI" on both services. Until one of these is done, a commit that
      fails tests still ships.
      If a promotion ever fails with "refusing to allow a GitHub App to create or update
      workflow" (GitHub refused the very first push that created the branch), add a
      repository secret `PROMOTE_TOKEN` (fine-grained PAT on this repo: Contents +
      Workflows read/write); the job uses it when present.

- [ ] **`APP_ENV=production` on the API and worker.** Since 2026-10-23 (N8) production
      checks are fail-closed: any APP_ENV other than development/dev/local/test - including
      unset - is production, so both services refuse to start if a dev stub is on or a
      safety-critical secret is missing (see `Config.ProductionProblems`). Set it explicitly
      anyway, and confirm both services start after this deploys:
      STUB_AI_ANALYSIS, unset ANTHROPIC_API_KEY / MASTER_ENCRYPTION_KEY / SUPABASE_URL,
      STORAGE_PROXY_BASE_URL, and (API only) missing IAP verification credentials.
- [ ] **`ALLOW_UNVERIFIED_IAP=true` is a stopgap (2026-10-23).** With `APP_ENV=production`
      the API refuses to start without `APPLE_SHARED_SECRET` and
      `GOOGLE_PLAY_CREDENTIALS_JSON`. Until the apps are in the stores, setting
      `ALLOW_UNVERIFIED_IAP=true` lets it start (with a warning in the log) while
      plans and therapy credits are granted WITHOUT a verified purchase. Set the
      store credentials and **remove the flag before launch**.
- [ ] **Redis request quota (Upstash).** The worker's two queue polls used the
      500,000-request free limit in a month. Defaults are now 30 s polls with backoff
      after errors (~175k requests/month for both queues); if the quota is still tight,
      move to a paid Upstash plan or Railway Redis. Watch the Upstash usage graph.
- [ ] **Secret rotation after the Railway incident:** follow docs/SECRET_ROTATION.md.
- [ ] **`REJECT_LEGACY_CIPHERTEXT=true` on the API and worker (N15)** once the API log says
      "no legacy ciphertexts remain" after a deploy - therapist notes then only open in the
      row-bound v2 format.
- [ ] Verify client IPs resolve correctly behind Railway (rate limits key on them): check the
      `ip` field in security logs. Adjust `TRUSTED_PROXIES` / `TRUSTED_PLATFORM_HEADER` if needed.

- [ ] `STUB_AI_ANALYSIS=false` and real `ANTHROPIC_API_KEY` set (reflections are canned stubs otherwise).
- [ ] `OPENAI_API_KEY` + `WHISPER_API_URL` pointing at the real Whisper API.
- [ ] `AZURE_TTS_KEY` + `AZURE_TTS_REGION` set for therapy voice output (Azure Speech:
      empathetic SSML styles for English personas + Hindi voices for Hindi turns). Optional
      `AZURE_TTS_USE_HD=true` upgrades to per-persona DragonHD multilingual voices
      (EN+HI+Hinglish in one voice, emotion auto-detected; ~$22/1M chars vs ~$15 — verify the
      chosen region serves HD voices, e.g. Central India since 2026-03). Optional
      `AZURE_TTS_VOICE_OVERRIDE` forces one voice for all personas (e.g.
      `en-IN-Aarti:DragonHDLatestNeural`) and wins over `USE_HD`. When Azure is unset, TTS
      falls back to OpenAI.
- [ ] `FCM_CREDENTIALS_JSON` + `FCM_PROJECT_ID` set so morning nudges and weekly-review pushes
      actually send (token exchange + client registration fixed 2026-06-11, see section 2c).
- [ ] `CORS_ALLOWED_ORIGINS` includes the therapist-portal production origin (defaults to localhost otherwise).
- [ ] `SUPABASE_URL` set so ES256 Supabase tokens validate via JWKS.
- [ ] Storage env points at Cloudflare R2 (not MinIO), presign expiry sane.
- [ ] **Bucket lifecycle rules (N7).** The API sets expiry rules on start
      (`tts/` 1 day; `audio/`, `therapy/`, `notes/` 2 days) so orphaned uploads
      don't stay in R2 forever. If the logs show "lifecycle rules not applied", the R2
      token lacks bucket-admin rights: add the same four rules in the Cloudflare
      dashboard (R2 → bucket → Settings → Object lifecycle rules).
- [ ] `JWT_SECRET` / `SUPABASE_JWT_SECRET` confirmed strong + matching Supabase project.
- [ ] Confirm DB migrations ran (18+ migrations, auto-run on API startup) and worker process is running alongside the API.

## 4. Monitoring & error tracking (the "maintenance portal" decision) 🟡

Decision: **do not build a custom portal** — use off-the-shelf monitoring. A homegrown portal
can't capture on-device crashes and would duplicate weeks of what these tools give free.

- [x] **Create a Sentry account** ✅ Done 2026-07-15: org `bharat-jain-i5`, **EU region**
      (Frankfurt, `de.sentry.io`) — free Developer tier, ~5k events/month.
  - [x] Mobile — ✅ wired 2026-07-15: `@sentry/react-native` ~7.2.0 + Expo config plugin
        (org/project set for source-map upload), `getSentryExpoConfig` in metro.config.js,
        init + `Sentry.wrap` in `app/_layout.tsx` (fail-silent: disabled when
        `EXPO_PUBLIC_SENTRY_DSN` unset; `sendDefaultPii: false`, errors only). DSN set in
        eas.json preview/preview-local/production profiles. Remaining:
        - [ ] Create a Sentry **auth token** (sentry.io → Settings → Auth Tokens) and add it
              to EAS: `eas env:create --scope project --name SENTRY_AUTH_TOKEN --value <token>`
              — needed so release builds upload source maps (builds succeed without it, but
              stack traces stay minified). Escape hatch: `SENTRY_DISABLE_AUTO_UPLOAD=true`.
        - [ ] Rebuild (`eas build`) — Sentry RN is a native module; no Expo Go / OTA-only.
  - [x] Backend — ✅ wired 2026-07-15: `pkg/monitoring` (fail-silent when `SENTRY_DSN`
        blank), `sentrygin` middleware on the API (panics + unhandled-500 capture in
        `middleware/errors.go`), worker panic capture (main + schedulers + job goroutines,
        re-panic preserved), pipeline failures report with `entry_id` / `session_id` at the
        DLQ point. Remaining:
        - [ ] Set `SENTRY_DSN` on Railway — on **both** the API and worker processes:
              `https://f0534905350a71a9caa0ce0c8d2eaefe@o4511737812287488.ingest.de.sentry.io/4511737888112720`
  - [x] Portal — ✅ wired 2026-07-15: `@sentry/nextjs` client-side only (portal is a
        static export - no server runtime). Init in `sentry.client.config.ts` (production
        builds only, `sendDefaultPii: false`, **no Session Replay** - the portal renders
        decrypted client notes), render-error capture in `src/app/global-error.tsx`,
        source-map upload via `withSentryConfig` in `next.config.js` (auth token in
        gitignored `.env.local`; upload skipped harmlessly when absent). Project slug
        `ode-portal` confirmed - source-map upload verified working 2026-07-15.
  - [ ] Set up alert rules: email/Slack on any new error type + on error-rate spike.
- [ ] **Uptime monitoring**: UptimeRobot (free) pinging `GET /health` every 5 min, alert on downtime.
- [ ] **Store dashboards**: check Android Vitals (Play Console) and Xcode Organizer crashes
      weekly after launch — these feed store ranking.
- [x] 🟢 **DLQ admin endpoints** ✅ 2026-10-23: `/admin/dlq/{entries,notes}` list, requeue and
      discard dead letters. Failed jobs actually live on the Redis DLQ lists
      (`WORKER_DLQ_KEY`, `WORKER_NOTES_DLQ_KEY`), not the unused `dead_letter_jobs` table.
- [ ] **Set `ADMIN_EMAILS`** on the Railway API service (comma-separated operator emails).
      Only accounts signed in through Supabase with a *verified* email qualify; while unset,
      the admin endpoints 404 for everyone. Optionally a small admin page in the portal later.

## 5. CI & repo hygiene 🟡

- [ ] **CI must run `go test -race ./...`** on Linux — the Windows dev machine has no gcc, so
      race-detector runs can only happen in CI. TESTING.md gates merges on this.
- [ ] CI: `go vet ./...`, mobile + portal `tsc --noEmit`, crisis-detection tests blocking.
- [ ] Gitignore `therapist-portal/out/` and `therapist-portal/.firebase/` build artifacts
      (currently committed; deploy from local build instead of git).
- [ ] Rotate any secrets that were ever committed (`google-services.json` was tracked before
      being removed — verify the Firebase API key restrictions, or rotate).

## 6. Nice-to-have before scale 🟢

- [ ] Crash-free baseline: run the production EAS build through TestFlight / internal testing
      track for at least a week before public release.
- [x] Sentry breadcrumbs around the upload flow ✅ 2026-10-23: category `upload` for every
      phase (presign → PUT → register), retry, resumed key, failure status, note-photo PUTs
      and offline-queue enqueue/flush outcomes (`mobile/src/services/telemetry.ts`). Data is
      allowlisted - phase, attempt, HTTP status, size bucket, mode - never audio keys, URLs,
      file paths or transcripts; a no-op without `EXPO_PUBLIC_SENTRY_DSN`.
- [ ] Backend structured-log retention: Railway logs are ephemeral; consider shipping zap logs
      to a free tier of Better Stack / Axiom if debugging needs history.
- [ ] Load-test the worker with concurrent entries (`make scale-worker N=3` exists; verify on prod infra).
- [ ] Google Fit implementation is still a stub (`src/services/health.ts` — iOS HealthKit works,
      Android pending Google Fit credentials). Fails silently, so not a blocker.

---

## Already verified as done (no action needed)

- Backend: all tests pass, `go vet` clean, crisis fail-safe enforced everywhere (incl. worker
  screener-error path), audio deleted after transcription, server-side session expiry,
  3-turn conversation cap, JWT alg allowlist, CORS allowlist, config panics on missing required envs.
- Mobile: TypeScript clean, offline queue now auto-flushes on reconnect (with mode preserved),
  account deletion (`DELETE /me`) wired in Settings (Apple requirement), data export, in-app
  crisis resources, mic/HealthKit permission strings, bundle IDs, EAS production profile.
- Therapist portal: TypeScript clean.
- Legacy dead code removed (`mobile/src/screens/`).
