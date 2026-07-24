# Disclaimer

Social Job Scanner is a personal, educational tool for triaging software-job
postings from public Telegram channels. It is provided "as is", without warranty
of any kind (see the [LICENSE](LICENSE)). **You are solely responsible for how you
deploy and operate it, and for complying with the terms of every platform, API,
and data source it touches.** Nothing here is legal advice.

The project is **not affiliated with, endorsed by, or sponsored by** Telegram,
LinkedIn, OpenAI, Alibaba/Qwen, Google, or any other third party. All product
names, logos, and trademarks are the property of their respective owners.

## Platform and API compliance

### Telegram
- The scanner reads channel messages through the **MTProto API using a regular
  user account** (via `gotd/td`), not the Bot API. Automating a user account is
  governed by the [Telegram Terms of Service](https://telegram.org/tos) and the
  [API Terms of Service](https://core.telegram.org/api/terms). Review them before
  use; account automation may carry account-level risk (including limits or
  bans), which you accept.
- Respect Telegram's rate limits. The code spaces requests and honours
  `FLOOD_WAIT`, but you remain responsible for not overloading the service.
- Only access channels you are entitled to read. Do not use this tool to
  circumvent access controls or to redistribute others' content.

### LinkedIn
- The tool resolves `lnkd.in` short links by fetching the public interstitial
  page through a headless browser to extract the destination URL. Automated
  access to LinkedIn is restricted by the
  [LinkedIn User Agreement](https://www.linkedin.com/legal/user-agreement) and may
  be prohibited. Enabling or relying on this behaviour is your decision and your
  responsibility.

### OpenAI
- The final-stage evaluator calls the OpenAI API. Your use is subject to the
  [OpenAI Usage Policies](https://openai.com/policies/usage-policies/) and the
  applicable API terms. Do not submit content you are not permitted to send to a
  third-party processor, and supply your own API key.

### Local models (llama.cpp / Qwen, etc.)
- Locally run models are governed by the license and acceptable-use terms on the
  specific model card you download. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Data protection and privacy

- Job postings and channel messages may contain **personal data of third parties**
  (recruiters, hiring managers, applicants). Processing such data can fall under
  the GDPR or other privacy laws. Determining and meeting any lawful basis,
  retention limits, and data-subject obligations is your responsibility.
- The candidate profile you configure (`data/candidate_profile.json`) and the
  ingested messages are stored **locally** in a SQLite database and the `data/`
  directory. They are not transmitted anywhere except to the third-party APIs you
  explicitly configure (e.g. OpenAI). Secure and dispose of this data
  appropriately.
- Do not publish scraped content, derived datasets, or model outputs in ways that
  infringe the rights of the original authors or the source platforms.

## Intended use

This software is intended for **individual, non-commercial, research and personal
productivity use**. It is not designed or warranted for mass data collection,
resale of scraped data, or any use that violates a platform's terms. If your
intended use is commercial or high-volume, obtain the appropriate API access and
permissions from each platform first.

By using this software you acknowledge that you have read this disclaimer and
accept full responsibility for your use of it.
