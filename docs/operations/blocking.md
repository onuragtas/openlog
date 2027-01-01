# Block an address at the firewall

When a finding names an address that attacks you, you can block it from the console. The block happens at your firewall or at Cloudflare, never on a host. A person approves every block, and every block ends by itself, after 7 days at the latest.

It is off until you set up a firewall. What openlog checks and stores is in [contracts/blocking.md](../contracts/blocking.md).

## Before you start: do not lock yourself out

1. **Have a second way in** to the firewall that the block rule does not cover: its console, a serial line, or a management network that is not in the rule.
2. **Limit the rule to the WAN side**, with the list as the *source*. Put the rules that let your own administration in **above** it.
3. Open **Security → Settings → Protected addresses** and enter your offices, your VPN, external monitoring, payment providers and partners. openlog never blocks them. It already refuses private and reserved addresses, the public
   addresses of your hosts and proven domains, its own, the scanner's, the firewall's and yours, Cloudflare, Fastly, Google's load balancers and public DNS servers. It does **not** know other CDNs, such as CloudFront: if your visitors come through one, enter its ranges.
4. **Try it once** with an address of your own that you can do without, such as a phone on mobile data, for one hour. Then unblock it and see that it works again.

**Behind a proxy** your firewall sees the proxy and not the visitor. For sites behind Cloudflare use [Cloudflare](#_3-cloudflare); a block at your own firewall would stop nothing there.

## 1. A list that the firewall fetches

openlog offers the blocked addresses at a secret address, one per line. openlog has no access to the firewall, so choose this when in doubt.

Open **Security → Settings → Add a list to fetch** and enter how often your firewall will fetch it. The address is shown once:

```text
https://apm.resoft.org/api/v1/public/blocklists/olb_...
```

Whoever has this address can read the list, and nothing else. **New address** replaces it; **Revoke address** makes it useless.

**A block starts at the next fetch, and it also ends at the next fetch.** A firewall that fetches once a day keeps an address blocked for up to a day longer than you chose. The console shows when the list was last fetched and from where, and warns when it takes longer than you entered.
Opening the address yourself counts as a fetch too.

| Add to the address | Effect |
|---|---|
| `?family=4`, `?family=6` | only IPv4 or only IPv6 addresses, for lists that hold one kind |
| `?empty=placeholder` | an empty list holds `192.0.2.1`, an address nobody has. Use it when your firewall takes an empty file for a failed download: it would keep the last address for ever |

**pfSense with pfBlockerNG:** *Firewall → pfBlockerNG → IP → IPv4 → Add*. Format *Auto*, state *On*, source the address with `?family=4&empty=placeholder`; action *Deny Inbound*; update frequency *Every hour*. Do the same under *IPv6* with `?family=6`.

**pfSense without a package:** *Firewall → Aliases → URLs*, type *URL Table (IPs)*. pfSense fetches such a table once a day at most, which is too slow for short blocks. Use pfBlockerNG or [the API](#_2-pfsense).

**OPNsense:** *Firewall → Aliases*, type *URL Table (IPs)*, refresh frequency 0 days and 1 hour, content the address. Then a block rule on WAN with this alias as the source.

**Linux with nftables.** Load this once, and again at every boot:

```text
table inet openlog {
  set blocked4 { type ipv4_addr; }
  set blocked6 { type ipv6_addr; }
  chain input {
    type filter hook input priority -10; policy accept;
    ip saddr @blocked4 drop
    ip6 saddr @blocked6 drop
  }
  chain forward {
    type filter hook forward priority -10; policy accept;
    ip saddr @blocked4 drop
    ip6 saddr @blocked6 drop
  }
}
```

and run this script every few minutes, with the address as its argument:

```sh
#!/bin/sh
# Makes the nftables sets equal to openlog's block list. When the download fails nothing changes.
set -eu
list=$(curl -fsS --max-time 20 "$1")
if printf '%s\n' "$list" | grep -qvE '^[0-9a-f.:]*$'; then
  echo "this is not a block list" >&2
  exit 1
fi
{
  echo 'flush set inet openlog blocked4'
  echo 'flush set inet openlog blocked6'
  for a in $list; do
    case $a in
      *:*) echo "add element inet openlog blocked6 { $a }" ;;
      *) echo "add element inet openlog blocked4 { $a }" ;;
    esac
  done
} | nft -f -
```

## 2. pfSense

openlog changes the addresses of one alias within seconds, through the REST API package.

On pfSense, once:

1. Install [pfSense-pkg-RESTAPI](https://pfrest.org) **version 2**.
2. *Firewall → Aliases → IP → Add*: name `openlog_block`, type **Host(s)**, no addresses. Save and apply.
3. *Firewall → Rules → WAN → Add*: action **Block**, address family IPv4+IPv6, protocol *Any*, source *openlog_block*. Put it below the rules that let your own administration in. Save and apply. openlog never touches rules.
4. *System → User Manager*: a user for openlog, with these privileges and no others. Never *WebCfg - All pages*.

   | Privilege | Why |
   |---|---|
   | `api-v2-firewall-aliases-get` | read the alias |
   | `api-v2-firewall-alias-patch` | change its addresses |
   | `api-v2-firewall-apply-get`, `api-v2-firewall-apply-post` | apply, and see that it was applied |

   The patch privilege is for every alias: pfSense has no narrower one. openlog changes only the one you name, but whoever steals the key could change others.
5. *System → REST API → Settings → Authentication Methods*: allow *Key*.
6. Create the key as that user; a key has the rights of the user who made it. Give the user `api-v2-auth-key-post` for this one call and take it away again:

   ```sh
   curl -u openlog -X POST https://fw.example.com/api/v2/auth/key -H 'Content-Type: application/json' -d '{"descr": "openlog"}'
   ```

   The key is in the field `key` of the answer and nowhere else.

In openlog: **Security → Settings → Add pfSense**. Enter `https://` and the address, the alias and the key. If pfSense has a certificate of its own, paste the certificate of the authority that signed it (*System → Certificates → Authorities → Export*); the name or address you enter must
be in pfSense's certificate. There is no way to switch the check off. Then press **Test connection**.

- The key is stored encrypted, so openlog needs `OPENLOG_SECRETS_KEY`. It cannot be read again and works for this address only.
- A private address, such as `https://10.0.0.1`, works where the operator allows private networks. That is the default, except when sign-up is open to others (`OPENLOG_SYNTHETICS_ALLOW_PRIVATE_NETWORKS`).
- **Addresses entered by hand stay.** openlog takes out only entries whose description begins with its own mark, `openlog:…`. An entry of openlog that you delete on pfSense stays deleted.
- pfSense applies all saved changes at once. If somebody has saved a rule and not applied it, openlog waits and says so, because it must not activate other people's work.
- **Connections that are open already go on** until they end: a rule is for new ones. To cut them, use *Diagnostics → States* and filter by the address.

## 3. Cloudflare

For sites behind Cloudflare. Your account needs an IP list and a rule that uses it. The Free plan has one custom list.

1. *Manage account → Configurations → Lists → Create new list*: name `openlog_block`, content type **IP**.
2. In every zone: *Security → WAF → Custom rules*, a rule with the expression below and the action **Block**.

   ```text
   (ip.src in $openlog_block)
   ```

   Put rules that let your own offices through above it.
3. *Manage account → Account API tokens → Create token → Custom token*: permission **Account → Account Filter Lists → Edit**, for this account only.
4. In openlog: **Security → Settings → Add Cloudflare**, with the account ID, the name of the list and the token. Press **Test connection**.

Entries made by hand stay, as with pfSense. Cloudflare changes one list of an account at a time, so a block can take a minute when somebody else is changing one.

## Block and unblock

On a finding that names an address on the internet, press **Block address**. Choose the address, for how long (1 hour to 7 days, 24 hours at first) and where, and type your password, with the two-factor code if you use one. People who sign in with single sign-on have to have signed in within the last 10 minutes.
**Security → Blocked addresses** takes an address typed by hand too, and lists what is blocked, by whom, why, until when, and whether each firewall has done it.

Blocking needs an admin or owner. In the mobile app it works as well (**Security → Blocked addresses**, or from a finding); the app asks for your password, and then not again for ten minutes. Firewalls are set up there under **Security → Settings**. **Renew** asks for everything again.

| State | Meaning |
|---|---|
| Being blocked, Waits for the next fetch | the firewall does not have it yet |
| Blocked, Fetched | the firewall has it |
| Blocked by hand there | somebody had entered the address at the firewall already. It stays there after the block |
| Removed at the firewall | somebody took it out there. openlog does not put it back; renew the block if you want it |
| Being unblocked | the block has ended and the address is still there |
| Left behind | the firewall was removed from openlog first. Take the address out yourself |

Your security channels get one message when an address is blocked, when somebody unblocks it, and when a firewall could not be updated. PagerDuty and Opsgenie get none.

## When a firewall cannot be updated

openlog tries again after 30 seconds, then less often, at least every 15 minutes. After three failures you get a message with the addresses concerned, and the finding *The firewall could not be updated* is open until it works again. The reason is next to the firewall in the settings.

**To stop everything:** switch the firewall off in **Security → Settings**. openlog takes all of its addresses out. If openlog itself is down, empty the alias or the list, or disable the block rule: nothing else of your firewall depends on openlog.

## How far this was tested

Against programs that follow the published APIs of pfSense's package and of Cloudflare, and the script in an nftables container. It has not run against a real pfSense, OPNsense, pfBlockerNG or Cloudflare account yet. Do the test with your own address above before you rely on it.
