# See who sends e-mail in your name

Anybody can write your domain into the From line of an e-mail. Mail providers check it, and they tell you every day what they saw, if your domain asks for it with a DMARC record. openlog reads these reports: you see every address that sends in your name, and get a finding when a stranger does.

## 1. Ask for the reports

Publish a TXT record `_dmarc.example.com`:

```
v=DMARC1; p=none; rua=mailto:dmarc@example.com
```

`p=none` changes nothing for your e-mail; it only asks for reports. Create a mailbox for the address that receives nothing else. The first reports come after a day.

## 2. Prove the domain

Reports are used only for domains you have proven. Add the domain under **Security → Scanner** and publish the record shown there. You do not have to switch scanning on.

## 3. Let openlog read the mailbox

Under **Security → E-mail senders** enter the mail server, user name and password. Many mail services need an app password for IMAP. The server must set `OPENLOG_SECRETS_KEY`, because the password is stored encrypted.

openlog reads the mailbox once an hour, over TLS on port 993, and changes nothing in it. Did reports arrive before the domain was proven? Choose **Read from the start**.

**Without a mailbox:** upload report files on the same page, or send them with an API key that has the role **Findings writer**:

```sh
curl -fsS https://apm.resoft.org/api/v1/security/dmarc/reports \
  -H "Authorization: Bearer $OPENLOG_FINDINGS_KEY" --data-binary @report.xml.gz
```

## 4. Look at the senders

| You see | It means | Do |
|---|---|---|
| Passes | SPF or DKIM is right | nothing |
| Passes partly | a service of yours that is set up halfway, or a forwarder | switch DKIM on for the service |
| Unknown sender | more than 10 messages in 7 days and none ever passed | your service? Add it to SPF and switch DKIM on. A mailing list or forwarder? Allow it. Nobody's? Somebody forges your domain |

## 5. Stop the forged ones

When all of your own e-mail has passed for 14 days, you get the finding "DMARC policy can be made stricter". Change the record to `p=quarantine`, and some weeks later to `p=reject`. Receivers then refuse what does not pass. Check before that no service is missing that sends rarely, such as yearly invoices.

## When it does not work

| You see | Do |
|---|---|
| "refused the user name or the password" | use an app password; some providers also have to switch IMAP on |
| "no secure connection" | the server's certificate must be valid for the name you entered |
| "openlog may not connect to…" | the server has a private address; the operator allows those with `OPENLOG_SYNTHETICS_ALLOW_PRIVATE_NETWORKS` |
| Reports "about other domains" | prove the domains that are named, then read from the start |
| No report for 3 days | look into the mailbox, and check the DMARC record. Findings stay as they are meanwhile |

Everything in detail: [the contract](../contracts/dmarc.md).
