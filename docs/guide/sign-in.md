# Protecting the sign-in

What openlog does about guessed and leaked passwords, and how to turn on two-factor sign-in. The details are in the
[API contract](../contracts/api.md#two-factor-sign-in).

## Two-factor sign-in

With it on, openlog asks for a six-digit code after the password. The code comes from an authenticator app on your phone (Google Authenticator,
1Password, Aegis and others; anything that reads TOTP). A password alone is then not enough to sign in.

**Turn it on**

1. Open **Settings → Security**, in the web console or the mobile app, and choose **Set up two-factor sign-in**.
2. Enter your password, scan the QR code with the authenticator app, and enter the six digits it shows. If that app is on the phone you are holding, press **Open an authenticator app on this phone**, or copy the key. The code is drawn on your device; no other service sees it.
3. Save the ten recovery codes. Each signs you in once if you lose the phone. They are shown only now.

From then on the web console and the mobile app ask for a code after the password. A code works once. Sessions that are open go on, and API keys are not
affected. Changing your password, making new recovery codes and turning it off again all need the password and a code.

## Single sign-on and invitations in the mobile app

**Continue with SSO** on the sign-in screen asks for your work e-mail address and opens the identity provider in the phone's browser. At the end the browser asks whether the app on this device may sign in: continue only if you have just started it.

An invitation or a confirmation link from an e-mail opens in the browser. To use it in the app instead, hold the link down to copy it and paste it under **I have a link from an e-mail**, on the first screens or under **Settings → Profile**. The app
cannot open such links by itself: they belong to your server, and a phone lets an app claim only addresses that were fixed when it was built.

## Sensitive changes in the mobile app

The app asks for your password again, and for a code if you use two-factor sign-in, before a change that would do harm in the wrong hands. There are two kinds:

- **For ten minutes:** blocking an address, setting up firewalls, the scanner and its targets, reviews with AI, custom checks, linking Telegram, the fleet and host identity, revoking keys, browser keys, the settings of the organization, and everything in the operator console.
  After that it does not ask for ten minutes, on that phone and in that organization only. **Close them now** under **Settings → Security** ends it earlier.
- **Every time:** what stays in force after that. Creating an API or license key, inviting somebody, changing roles or removing a member, changing single sign-on, your password, your second factor and recovery codes, and deleting an
  account or an organization. You get an e-mail about it if the server sends any.

If you have no password because you use single sign-on, the app cannot confirm that it is you: make these changes in the web console. Lost the phone? End its session under **Settings → Security** in the web console, or change your
password: both end it at once.

**Lost the phone?** Sign in with a recovery code, turn two-factor sign-in off and set it up again. Without recovery codes an admin can reset it under
**Settings → Members** (for an owner: another owner). If you are in more than one organization, or nobody else can help, the operator of the server resets it:

```sh
openlog-admin reset-two-factor --email ada@example.com
```

**Accounts with single sign-on** have no password here. Their second factor is the identity provider's business.

### Requiring it

**Settings → Organization → Required for everybody who signs in with a password.** You need it yourself before you can require it.

- Members without it can still sign in, but see only the page to set it up until they have.
- Sessions that were open at that moment go on until they end (at most 7 days in a browser and 90 days in the mobile app with the default settings). **Settings → Members** shows who has it.
- API keys and single sign-on are not affected.

### What the server needs

`OPENLOG_SECRETS_KEY`, the key that also encrypts the secrets of alert channels. The install script creates one. Without it, two-factor sign-in cannot be set up, and the
console says so. **Keep the key with your backups:** if it is lost or changed, codes of the app can no longer be checked. The server then refuses them (it never lets somebody in
without one); recovery codes still work, and `openlog-admin reset-two-factor` turns it off. To change the key on purpose, see `OPENLOG_SECRETS_KEY_PREVIOUS` and
`openlog-alert rotate-secrets` in the [configuration](../contracts/config.md).

If you go back to a version from before two-factor sign-in, that version signs people in with the password alone.

## Guessed passwords

Failed sign-ins are slowed down in three ways at once, with the default settings:

| Counted for | Free attempts | After that |
|---|---|---|
| one account from one place | 10 | 15 minutes of waiting |
| one account from all places it has never signed in from | 10 | 30 seconds, doubling up to 15 minutes; about 100 attempts a day |
| one address, over all accounts | 50 | the same; about 300 attempts a day |

`OPENLOG_LOGIN_MAX_FAILURES` and `OPENLOG_LOGIN_WINDOW` change these numbers. The message is the same whether the account exists or not.

**Nobody can lock you out for good.** A browser or an address you have signed in from in the last 90 days has a counter of its own, so attempts from elsewhere do not count
against you. Only signing in from a new place can take a while during an attack; the wait ends by itself. Open sessions are never affected.
An operator ends the wait with `openlog-admin reset-password`.

Failed sign-ins are in the audit log as `user.login_failed` (at most 20 an hour per account, without the password), and admins get
[security findings](../contracts/security.md) for many failures, for a sign-in from a new place after many failures, and for a right password with a wrong code.

## Behind a proxy

If a reverse proxy, load balancer or tunnel stands in front of openlog, set `OPENLOG_API_TRUSTED_PROXIES` to its address or network. Otherwise every request
seems to come from the proxy: the audit log and the session list show its address, the limit per address is switched off for a proxy in a private network, and everybody who signs
in through the proxy from a new browser shares one counter per account. openlog-api logs a warning when it sees this. `install-server.sh --domain` sets it for you when the proxy is on the same server and the UI port is
bound to the loopback interface (`OPENLOG_API_PORT=127.0.0.1:8080`), so that nobody can go around the proxy; otherwise it tells you to.
