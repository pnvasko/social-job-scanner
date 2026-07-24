# Third-Party Notices

Social Job Scanner is distributed under the [MIT License](LICENSE). It depends on
third-party software and models that remain under their own licenses, listed
below.

> **Best-effort notice.** The license identifications below are provided for
> convenience and reflect each project's stated license at the time of writing.
> The **authoritative** terms are the `LICENSE`/`COPYING` file in each project's
> own source repository. If any entry here conflicts with the upstream license,
> the upstream license governs. To regenerate an authoritative report, run
> `go-licenses report ./...` in `services/` and
> `pnpm --dir ui licenses list` for the frontend.

None of these dependencies are redistributed as part of this repository; they are
fetched at build time by Go modules and pnpm. The GGUF model and the
`llama-server` / Google Chrome binaries are obtained separately by the user (see
`README.md`).

## Backend — Go modules

| Module | License (best-effort) |
|---|---|
| github.com/JohannesKaufmann/html-to-markdown | MIT |
| github.com/acaloiaro/neoq | MIT |
| github.com/angelnicolasc/graymatter | MIT |
| github.com/chromedp/cdproto | MIT |
| github.com/chromedp/chromedp | MIT |
| github.com/go-logr/zapr | Apache-2.0 |
| github.com/go-shiori/go-readability | MIT |
| github.com/go-telegram/bot | MIT |
| github.com/gofrs/uuid | MIT |
| github.com/gotd/td | MIT |
| github.com/knadh/koanf | MIT |
| github.com/modelcontextprotocol/go-sdk | MIT |
| github.com/openai/openai-go | Apache-2.0 |
| github.com/ory/herodot | Apache-2.0 |
| github.com/pkg/errors | BSD-2-Clause |
| github.com/segmentio/encoding | MIT |
| github.com/stretchr/testify | MIT |
| github.com/uptrace/bun (driver/pgdriver) | BSD-2-Clause |
| github.com/uptrace/bunrouter (+ extra/bunrouterotel) | BSD-2-Clause |
| github.com/uptrace/go-clickhouse | BSD-2-Clause |
| github.com/uptrace/opentelemetry-go-extra/otelzap | BSD-3-Clause |
| github.com/uptrace/uptrace-go | BSD-3-Clause |
| github.com/urfave/cli | MIT |
| github.com/vmihailenco/taskq | BSD-2-Clause |
| github.com/zeebo/xxh3 | BSD-2-Clause |
| go.opentelemetry.io/otel (+ contrib, propagators, metric, trace) | Apache-2.0 |
| go.uber.org/fx | MIT |
| go.uber.org/zap | MIT |
| golang.org/x/exp, net, sys, text | BSD-3-Clause |
| modernc.org/sqlite | BSD-3-Clause |

Transitive (indirect) dependencies are omitted here; see `services/go.mod` and
the generated report for the complete set.

## Frontend — npm packages

| Package | License (best-effort) |
|---|---|
| vue | MIT |
| vue-router | MIT |
| pinia | MIT |
| pinia-plugin-persistedstate | MIT |
| naive-ui | MIT |
| @vicons/carbon, @vicons/ionicons5, @vicons/material | MIT |
| axios | MIT |
| lodash | MIT |
| qs | BSD-3-Clause |
| dotenv | BSD-2-Clause |
| vite / @vitejs/plugin-vue (build) | MIT |

## Machine-learning models

| Model | License (verify on the model card) |
|---|---|
| Qwen family GGUF (e.g. `Qwen3.5-2B-Q4_K_M.gguf`) | Apache-2.0 (per the Qwen model card) |

The specific quantized GGUF is downloaded by `iac/download_models.sh`. **Model
licenses vary by release** — always read the license and acceptable-use terms on
the exact model card you download. Some derivatives, quantizations, or fine-tunes
carry different or additional terms than the base model.

## External runtime tools (not bundled)

| Tool | License / Terms |
|---|---|
| llama.cpp (`llama-server`) | MIT — built locally via `iac/llama_cpp.sh` |
| Google Chrome | Proprietary — subject to the Google Chrome Terms of Service; launched by the MCP service via the DevTools protocol, not redistributed here |

## Regenerating this file

```sh
# Go
go install github.com/google/go-licenses@latest
go-licenses report ./... > /tmp/go-licenses.csv   # run from services/

# Frontend
pnpm --dir ui licenses list
```
