# Deltatronix Agent

Run Deltatronix AI vision tasks on your own computer. The agent connects your
Deltatronix account to a local model server, processes assigned tasks, and sends
the results back to Deltatronix.

Use the desktop app for a window and system-tray controls, or the headless version
for a terminal or server. The agent initiates its connection to Deltatronix, so
you do not need to set up port forwarding.

## What you need

- **The agent itself**: download it from
  [Releases](https://github.com/Deltatronix/Deltatronix-agent/releases), or
  build it from source with **Git and Go 1.26 or newer**.
- **A local model server**, such as [Ollama](https://ollama.com/download) or
  [LM Studio](https://lmstudio.ai), with a compatible vision model installed.
- **A Deltatronix account and pairing code** to connect the agent and receive tasks.

You can build this repository on its own. Pairing and running Deltatronix tasks
require access to the Deltatronix service. The agent does not include a model
server or download models for you.

## Download a release

Each release has one file per platform:

| File | Platform |
| --- | --- |
| `dtx-agent-darwin-arm64` | macOS, Apple silicon, desktop app |
| `dtx-agent-darwin-amd64` | macOS, Intel, desktop app |
| `dtx-agent-windows-amd64.exe` | Windows x64, desktop app |
| `dtx-agent-windows-arm64.exe` | Windows on Arm, desktop app |
| `dtx-agent-linux-amd64` | Linux x64, desktop app |
| `dtx-agent-linux-arm64` | Linux Arm64, desktop app |
| `dtx-agent-linux-amd64-headless` | Linux x64, headless (servers, containers) |
| `dtx-agent-linux-arm64-headless` | Linux Arm64, headless (servers, Raspberry Pi) |
| `llm.txt` | The default settings template |
| `SHA256SUMS` | SHA-256 of every file above (`sha256sum -c SHA256SUMS`) |

The desktop builds also run headless with `run --headless`. Rename the file to
`dtx-agent` (`dtx-agent.exe` on Windows) and make it executable on macOS and
Linux:

```sh
mv dtx-agent-darwin-arm64 dtx-agent
chmod +x dtx-agent
```

The binaries are not code-signed. macOS blocks a downloaded unsigned binary
with "cannot be opened because the developer cannot be verified"; after
checking the file came from this repository's release page, clear the
download flag once with `xattr -d com.apple.quarantine dtx-agent`. Windows
SmartScreen may ask you to confirm with **More info → Run anyway**.

### Automatic updates

A running agent checks this repository's latest release when it starts and every
six hours. When the release is newer, it downloads the file for its own platform,
checks it against the release's `SHA256SUMS`, and only then replaces its own
binary and restarts. It waits until no job is running, and logs
`auto-update: installing dtx-agent vX.Y.Z (was A.B.C) and restarting`. A release
without `SHA256SUMS`, a file that does not match it, or a folder the agent cannot
write to leaves the current version running, with the reason in the log.

Because releases are not code-signed, the checksum proves the file is the one the
release workflow published, not who published it. Turn updates off with
`--no-update` (`dtx-agent run --no-update`) or `DTX_AGENT_NO_UPDATE=1`; the
Docker image sets that variable, since an image is updated by pulling a new one.

## Build from source

Clone this repository, or fork it first and use your fork's URL:

```sh
git clone https://github.com/Deltatronix/Deltatronix-agent.git
cd Deltatronix-agent
```

Choose one of the following builds. Go downloads the required packages during
the first build.

### Desktop app

The desktop app uses Fyne and requires a C compiler and platform development
libraries. Follow the [Fyne setup guide](https://docs.fyne.io/started/) for your
operating system. On macOS, install the Xcode Command Line Tools; on Windows,
use a compatible C compiler as described in that guide.

On Ubuntu or Debian, install the desktop dependencies:

```sh
sudo apt-get update
sudo apt-get install -y build-essential libgtk-3-dev libayatana-appindicator3-dev libgl1-mesa-dev xorg-dev libxkbcommon-dev
```

Build on macOS or Linux:

```sh
CGO_ENABLED=1 go build -tags gui -o dtx-agent .
./dtx-agent
```

Build on Windows using PowerShell:

```powershell
$env:CGO_ENABLED = "1"
go build -tags gui -ldflags "-H=windowsgui" -o dtx-agent.exe .
.\dtx-agent.exe
```

### Headless agent

This build has no window or tray icon and does not require the desktop libraries:

```sh
go build -o dtx-agent .
```

On Windows, use `go build -o dtx-agent.exe .` and run commands with
`.\dtx-agent.exe` instead of `./dtx-agent`.

Pair the agent before starting it, as described below. Always use
`run --headless` with this build.

## Connect your agent

### 1. Start your local model server

Install and start Ollama or LM Studio. In LM Studio, load a vision model and
start its local server from the **Developer** tab.

The default connection is Ollama at `http://localhost:11434/v1`. For LM Studio,
open the agent's **Settings**, select **LM Studio**, save, and restart. Its
default URL is `http://localhost:1234/v1`.

For a headless setup, edit the per-user `llm.txt` file described under
[Configuration](#configuration). Running `./dtx-agent run --headless` once creates
that file, even if the agent has not been paired yet.

### 2. Pair with Deltatronix

In Deltatronix, open **Settings → Local agents → Add agent** and get a pairing
code. Enter it on the desktop app's **Status** page and select **Pair**.

From a terminal, replace `YOUR_PAIRING_CODE` with your code:

```sh
./dtx-agent pair YOUR_PAIRING_CODE
./dtx-agent run --headless
```

### 3. Check that the agent is ready

The **Status** page shows the Deltatronix connection and local model server
status. The agent checks for a compatible vision model and reports missing
models in its logs. Install a model requested by the agent; with Ollama, use
`ollama pull` followed by the model name shown in the log.

Keep the model server and agent running while you use local AI features in
Deltatronix. The agent retries automatically if a connection is interrupted.
Retries use jittered backoff from one to sixty seconds. Authentication rejection
(WebSocket 4401) and policy/rate-limit rejection (1008) retain that backoff even if
the WebSocket upgrade succeeded. Temporary backend failures can also reject
authentication, so the agent keeps retrying instead of deleting its pairing.
If the pairing was revoked, get a new code, pair again and restart the headless
agent; in the desktop app, use Disconnect and then Pair. Each ended connection
cancels and joins its jobs before the connect loop retries.

## Local Shape execution

The same paired agent can run bounded Shape regeneration and STEP/STL exports
without a model server. This first native runtime supports Docker Linux arm64
with cgroup v2 (including Docker Desktop on Apple Silicon). Install Docker and
pull the pinned base image once:

```sh
docker pull node@sha256:78bc820a7a6148e8c48731eca18dbb9b6b2c05ac4a52138479be565f2831682d
```

Pair and run the agent normally. It advertises `shape.native.v1` when the local
containment prerequisites pass. The server selects the runtime release; the agent
downloads it through the existing authenticated connection, verifies its
Ed25519 signature against the pinned key for its declared key ID, checks the
archive, executable and WASM hashes, and runs its compiled Deno executable.
Companion 0.2.1 accepts `shape-native-release-2026-11` for existing releases
and `shape-native-release-2026-12` for new releases. Upgrade the paired
Companion before selecting a December-signed runtime. The base image supplies system libraries. Runtime downloads do
not require a GitHub token or local Deno installation.

Each job has a read-only filesystem, no network, an unprivileged user, 1 GiB
memory with no swap, one CPU and at most 64 processes. Inputs and outputs have
explicit size limits. The agent renews its server lease every second and kills
the container if the lease expires, pairing disconnects, or cancellation cannot
finish within 250 ms. Containers are removed after jobs; reconnecting removes
orphaned containers belonging to this pairing. Unsupported platforms refuse
native work while vision capabilities continue independently.

Regeneration returns a verification receipt for the saved document version.
Exports upload real project files through the server's normal storage path.

Assembly verification uses each saved source version and configuration, even
when newer versions exist. Missing or inaccessible pinned sources require an
explicit fix; verification never advances sources automatically or saves derived
poses into the assembly. Part regeneration and STEP/STL exports remain available.

## Everyday use

- **Open the desktop app:** run `./dtx-agent`.
- **Find a running app:** use its system-tray icon and select **Open**. A paired
  agent starts in the tray; closing its window keeps it running.
- **Stop the desktop app:** select **Quit** from the tray menu.
- **Run without a window:** use `./dtx-agent run --headless`; press Ctrl+C to stop
  an agent running in your terminal.
- **Disconnect your account:** select **Disconnect** on the desktop **Status**
  page, or revoke the agent from Deltatronix.
- **Start on login:** enable **Start automatically on login** in Settings.

The startup and PATH options are also available from a terminal:

| Action | Command |
| --- | --- |
| Start the desktop app on login | `./dtx-agent autostart enable` |
| Start the headless agent on login | `./dtx-agent autostart enable --headless` |
| Turn off startup on login | `./dtx-agent autostart disable` |
| Add the agent to PATH | `./dtx-agent path add` |
| Remove it from PATH | `./dtx-agent path remove` |

Choose the startup command that matches your build. On Linux, add
`--mode systemd` to `autostart enable --headless` to use a user systemd service.
After adding the agent to PATH, you can use `dtx-agent` without the `./` prefix.

## Configuration

The agent stores its settings in your user configuration folder. Set
`DTX_AGENT_CONFIG_DIR` to an absolute directory to use a separate pairing/profile
without changing the desktop pairing. For clipboard-based pairing, pipe the
code to `dtx-agent pair --code-stdin` so it does not appear in process arguments.

Default locations:

| Operating system | Default folder |
| --- | --- |
| macOS | `~/Library/Application Support/dtx-agent/` |
| Linux | `~/.config/dtx-agent/` (or `$XDG_CONFIG_HOME/dtx-agent/` if set) |
| Windows | `%AppData%\dtx-agent\` |

- **`llm.txt`** contains the model server URL and logging settings. The agent
  creates it on first run. Edit it through **Settings**, or directly for a
  headless setup, then restart the agent.
- **`config.json`** stores your pairing credentials. Keep it private and out of
  your fork or commits.
- **`dtx-agent.log`** contains runtime logs by default. Desktop users can also
  view logs in **Settings**.

Example `llm.txt`:

```ini
backend_url=http://localhost:11434/v1
log=on
log_dir=
log_max_size_mb=10
log_max_files=3
```

Leave `log_dir` empty to keep logs in the configuration folder. The
[`llm.txt`](llm.txt) in this repository is the default template; edit your
per-user copy to change the running agent's settings.

## Local tool chat: companion-side support

Tool chat is opt-in. In your per-user `llm.txt`, set `chat_model` to the **exact**
installed ID from the model server's `/v1/models` response, and set
`chat_context_tokens` to a positive cap you have verified for that model. For
example, an installed Ollama `gemma4:latest` can be selected with:

```ini
backend_url=http://127.0.0.1:11434/v1
chat_model=gemma4:latest
chat_context_tokens=131072
```

Restart after editing. The GUI preserves these two keys when saving settings;
edit them in the file. Empty model and zero cap disable chat. Missing, invalid,
or uninstalled selections never pick another model. Chat accepts only loopback
HTTP(S) `/v1` servers, disables HTTP proxies and rejects redirects. Existing
vision model matching and substitution stay unchanged.

The companion advertises `llm.chat` only after listing the selected installed
model and receiving one valid scripted tool call from it. That probe runs real
inference, so it runs once per connection and again only after the selected
model leaves and returns to the `/models` listing; the 60-second recheck only
lists models. The probe allows 1,024 output tokens so a thinking model (for example
`qwen3:8b`) can reason before its call. A failed probe leaves chat unavailable
until the next connection and logs why. A chat job that arrives before this
connection's probe has answered (the backend restores `llm.chat` on reconnect)
fails with `CHAT_PROBE_PENDING`, so the editor asks the user to try again
instead of reporting a lost model.

Every capabilities frame names the companion's `version`. With `llm.chat`, it
also names the model, its context cap and the request bytes the model's
tokenizer packs into one token, measured on the probe (1 to 3; 1 when the
server reports no usage):

```json
{"type":"capabilities","version":"0.1.4","capabilities":["llm.chat"],"chat":{"model":"gemma4:latest","contextTokens":131072,"bytesPerToken":3}}
```

On Ollama (detected by `GET /api/version` next to `/v1`), chat runs through the
native `/api/chat` endpoint with `options.num_ctx` set to `chat_context_tokens`,
because Ollama's `/v1` endpoint takes no context size and would run the model at
the server default, silently cutting long prompts. Other servers (LM Studio and
the rest) use `/v1/chat/completions`; set the model's context in the server to
at least `chat_context_tokens`.

The only ingress is the existing outbound bearer-paired `/compute/ws`
connection. No inbound bridge or local tool/shell execution exists. The model
emits tool calls for the browser to validate and execute.

The assignment contract is `type: "job.assign"`, a separate
`jobType: "LLM_CHAT_TOOLS"`, a unique `jobId`, RFC 3339 `expiresAt` in the next
five minutes, and `payload: { model, messages, tools, maxTokens }`. `model` must
equal the advertised model. Unknown fields, duplicate JSON members and invalid
UTF-8 are rejected. Text messages use `system`, `user`, `assistant` or `tool`
roles; historical tool calls/results must form complete pairs. Images use the
existing vision path. `responseSchema`, streaming, and additional provider
options are unsupported in this chat contract.

Tools use OpenAI function descriptors with `strict: true` and an object
`parameters` schema, which is passed to the model unchanged. The browser runtime
owns argument validation. The companion checks only that each tool call names an
advertised tool and carries a JSON object of at most 8 KiB; arguments of the
wrong type reach the browser, which returns a recoverable refusal to the model.
A call that fails the companion's check does not fail the job: the model sees
why as that call's tool error. A round with valid calls returns only those, and
the refused calls rejoin the round, with their errors, when a later job of the
turn replays it (kept in memory for one hour). A round with no valid call is
answered with its errors and asked again, at most twice, before the job fails
with `CHAT_INVALID_TOOL_CALL`.
A completion that stops at `maxTokens` (`finish_reason: "length"`) fails with
`CHAT_TRUNCATED`. A job whose model does not finish within its time limit fails
with `CHAT_LOCAL_TIMEOUT`; an assignment that arrives already expired fails with
`CHAT_EXPIRED`, the code the backend also uses for a job never picked up.

| Limit | Bound |
| --- | --- |
| Assignment / local request / upstream response | 64 KiB each |
| Normalized completion | 60 KiB, leaving room for the result envelope |
| Messages / tools / calls per assistant message | 64 / 20 / 8 |
| Message content / tool arguments | 16 KiB / 8 KiB |
| Tool description | 8 KiB |
| Installed model listing | 64 KiB / 256 IDs / 200 bytes per ID |
| Explicit context / output cap | 1 to 1,048,576 / 1 to 8,192 tokens |
| Probe / inference timeout | 180 seconds each; earlier expiry or cancellation wins |

Context admission counts serialized input bytes at the probe's measured bytes
per token, plus 1,024 tokens of framing allowance and the requested output cap. A request that
does not fit is refused rather than truncated. Results use the existing
`job.result` envelope with `ok`, and either a stable error code or normalized
OpenAI `model`, single `choices` entry and `usage`. Extra upstream metadata and
private reasoning fields are omitted. Raw messages, arguments and tokens are
not logged.

One shared slot handles vision and chat jobs. Cancellation, expiry, unpairing
and connection loss abort in-flight chat HTTP requests. Accepted chat job IDs
remain blocked for one hour across reconnects under the same API URL, agent ID
and pairing token. The process retains at most 4,096 tombstones and refuses new
jobs when full, rather than evicting unexpired protection. This is process-local
replay protection; it does not survive agent restart. Backend leases, ownership,
project scope and durable duplicate-result handling still belong to the backend.

The backend `LLM_CHAT_TOOLS` job type and capability dispatch are a separate
dependency.
This companion support and its synthetic paired-backend tests do **not** prove
real platform dispatch or an editor inspect/edit/check/save/reopen workflow.
Geometry still requires the open editor.

### Opt-in live local-model check

The live test uses a temporary test profile and the real selected local model,
with a synthetic authenticated backend. It makes no hosted calls, downloads no
models and leaves your normal configuration untouched. It is skipped unless all
three variables are supplied. On the development Mac, run through the shared
heavy-check queue (allow cold-start time):

```sh
export PATH=/Users/diandeskov/.nvm/versions/node/v22.23.2/bin:$PATH
export GOTOOLCHAIN=go1.26.0 CGO_ENABLED=0
DTX_LIVE_CHAT_URL=http://127.0.0.1:11434/v1 \
DTX_LIVE_CHAT_MODEL=gemma4:latest \
DTX_LIVE_CHAT_CONTEXT_TOKENS=131072 \
/Users/diandeskov/Documents/GitHub/Deltatronix/dtx-heavy.sh local-chat-live -- \
  go test -count=1 -v -timeout=6m -run '^TestLivePairedLocalChatTools$' .
```

This checks production installation/probing and a real model tool call through
the job handler. It sends the returned assistant call and a synthetic tool result
with that exact call ID back to the same selected model, checks the follow-up
completion acknowledges the synthetic receipt, then cancels a third accepted job.
Deterministic
HTTP fixtures separately check aborting an in-flight model request. A skipped
live test is not a successful live-model proof.

## Troubleshooting

| Problem | What to check |
| --- | --- |
| “This build has no GUI” | Run with `run --headless`, or rebuild with `-tags gui` for the desktop app. |
| “Not paired” | Pair from the desktop Status page or run `./dtx-agent pair YOUR_PAIRING_CODE`. |
| Model server is unreachable | Start your model server and check `backend_url` in Settings or `llm.txt`. |
| Connected, but no vision model is available | Check the logs for the requested model and install or load it in your model server. |
| The desktop window is missing | Check the system tray and select **Open**. |
| Desktop build fails on graphics or C libraries | Check the Fyne prerequisites and the desktop dependencies listed above. |

## Development

Run the tests with:

```sh
go test ./...
```

The [`Dockerfile`](Dockerfile) builds a headless container. Mount your paired
`config.json` and your `llm.txt` in `/home/nonroot/.config/dtx-agent/`. Set
`backend_url` to a model server address the container can reach; inside a
container, `localhost` refers to the container itself.

### Releasing

Releases are built and published by
[`.github/workflows/release.yml`](.github/workflows/release.yml) when a `v*`
tag is pushed. Maintainers with push access to `Deltatronix/Deltatronix-agent`:

1. Set `version` in [`version.go`](version.go) to the new version (for
   example `0.2.0`), merge that change to `master`, and pull it.
2. Run `go test ./...` on `master`.
3. Tag the merged commit with the same version and push the tag:

   ```sh
   git tag -a v0.2.1 -m "dtx-agent 0.2.1"
   git push origin v0.2.1
   ```

4. The workflow refuses a tag that differs from `version.go`, runs the tests,
   builds six desktop binaries and two Linux headless binaries listed under
   [Download a release](#download-a-release), and publishes them as the GitHub
   release for the tag.
   Watch it with `gh run watch` and check the release page lists every file.
5. On a Mac, download the `darwin-arm64` file and pair and run it once to
   confirm it connects.

No signing keys or secrets are needed: the workflow publishes with the
repository's own `GITHUB_TOKEN`. A failed run publishes nothing; fix the cause
on `master`, delete the tag (`git push origin :v0.2.1`, `git tag -d v0.2.1`),
and tag again.

Issues are disabled. Authorized maintainers use pull requests from branches in
this repository. Developers can fork, clone, and build the agent, and keep
changes in their own forks.

### Offline Pack runtime release review (prerequisite)

`go run ./cmd/pack-runtime-release` signs or verifies a **local** `pack-readonly`
executable descriptor. It shares Shape's canonical Ed25519 signing representation,
while Pack's descriptor fixes the domain/action (`pack.evaluate_snapshot`), Deno
2.9.8, Pack Core version, platform, full worker-host source commit and bounded
executable size/SHA-256. Its immutable ID covers that entire tuple. No URL, shell
argument or task scope is accepted in a descriptor.

The default is contract 1 with Pack Core 0.1.0. A release operator supplies
their independently reviewed key and selection:

```sh
go run ./cmd/pack-runtime-release sign \
  --binary ./pack-readonly --platform darwin-arm64 \
  --worker-host-commit <full-reviewed-commit> \
  --key-id <release-key-id> --private-key <PKCS8-Ed25519-PEM> > descriptor.json

go run ./cmd/pack-runtime-release verify \
  --binary ./pack-readonly --descriptor ./descriptor.json --platform darwin-arm64 \
  --key-id <reviewed-key-id> --public-key <reviewed-public-PEM> \
  --artifact-id <independently-reviewed-artifact-id>
```

For a structured release, add `--contract-version 2` to both commands. For
signing, also supply `--pack-core-version` and the matching reviewed worker-host
commit. Each command takes the explicit platform of the reviewed executable,
which may differ from the operator's host.

```sh
go run ./cmd/pack-runtime-release sign --contract-version 2 \
  --binary ./pack-readonly --platform linux-arm64 --pack-core-version 0.1.8 \
  --worker-host-commit a58661454d5465b884d9c0edcc271abd19e16074 \
  --key-id <release-key-id> --private-key <PKCS8-Ed25519-PEM> > descriptor-v2.json

go run ./cmd/pack-runtime-release verify --contract-version 2 \
  --binary ./pack-readonly --descriptor ./descriptor-v2.json --platform linux-arm64 \
  --key-id <reviewed-key-id> --public-key <reviewed-public-PEM> \
  --artifact-id <independently-reviewed-v2-artifact-id>
```

The sign/verify commands do not generate a production key, install trust, download
or execute a runtime, change agent configuration or advertise a Pack capability.
Signing records the release operator's source/build assertion; verification proves
that assertion's signature and exact bytes, not process confinement or backend
resource authorization. Never take trust pins from a queued task or its descriptor.

Production Pack signer/key distribution and Companion paired job transport remain
required by backend #748. UI #157 now proves standalone relative job reads after
build-tree removal; that local proof is not a production release or access grant.
The optional actual fixture test uses that reviewed portable build:

```sh
PACK_RUNTIME_FIXTURE_BINARY=/scratch/pack-readonly \
PACK_RUNTIME_FIXTURE_ROOT=/scratch/input \
  go test ./cmd/pack-runtime-release -run TestActualCompiledPackWorkerRelease -v
```

It generates a temporary test key, signs/verifies those exact compiled bytes, runs
them through the one-shot host below and checks read-only output, foreign caller/
tamper/cancellation refusal, unchanged source input and private-directory cleanup.
No runtime, key or fixture is committed by that test.

### Supervised local Pack fixture (prerequisite)

The explicit offline `run-fixture` command executes only a signed, independently
selected portable worker built from reviewed UI commit
`29d7f3cf0a57dd825e499760b6d36adb4842d249`, for the current macOS/Linux platform.
It supports asset-free `pack.evaluate_snapshot` tasks with an empty approved brief.
It is not connected to pairing, registration, backend authorization or job claims.

```sh
go run ./cmd/pack-runtime-release run-fixture \
  --binary ./pack-readonly --descriptor ./descriptor.json --platform darwin-arm64 \
  --key-id <reviewed-key-id> --public-key <reviewed-public-PEM> \
  --artifact-id <independently-reviewed-artifact-id> \
  --input-directory <trusted-local-fixture> --principal user:caller-a
```

The trusted input contains regular `scope.json`, `task.json` and `snapshot.json`
files in the UI worker's existing format. The host checks exact caller, project,
PACK/revision/action/snapshot binding and raw snapshot SHA-256; asset references,
nonempty briefs, symlinks and additional controls refuse. Metadata is capped at
64 KiB per file, snapshot at 16 MiB and executable at 128 MiB. It detaches input
and the verified executable into a private temporary directory, with a fixed
`job` child, fixed arguments, no stdin and an empty child environment.

The child has a five-second outer deadline. Cancellation sends an interrupt,
then kills after a 250 ms grace period and waits for child exit before cleanup.
Stdout/result is capped at 64 KiB and stderr at 16 KiB using the existing Shape
bounded writer. Only a single exact `waiting_for_input`/`readOnly` result for the
bound revision is returned; stale/writable/extra evidence refuses. The human
summary is not parsed as snapshot provenance. Errors return no successful result,
and the private run directory is removed on both success and failure.

The reviewed compiled Deno build supplies `--allow-read=job --no-prompt` and
deny-net/env/run/write permissions; signature verification does not independently
inspect those permissions or attest an OS sandbox. This is a local release
fixture operation, without privileged execution or installed trust. No hard
memory/process-tree/container isolation is claimed. Production signer/key
ownership, scoped paired transport and structured runtime/attempt/lease receipts
remain required before backend execution; caller-authored local scope is not a
backend authorization grant.

### Opt-in paired Pack project advertisement (prerequisite)

The daemon can send Backend's `runner.register` on its existing authenticated
paired WebSocket. It is disabled unless an operator independently installs
`pack-runner.json` beside the pairing `config.json` (or in the explicit
`DTX_AGENT_CONFIG_DIR` profile). The approval is **not** downloaded from a job,
server frame, descriptor or pairing response. Its shape is:

```json
{
  "apiUrl": "https://your-reviewed-api.example",
  "agentId": "your-exact-paired-agent-id",
  "projectIds": ["your-approved-project-id"],
  "binary": "/absolute/reviewed/pack-readonly",
  "descriptor": "/absolute/reviewed/descriptor.json",
  "publicKey": "/absolute/independently-approved/public.pem",
  "keyId": "independently-approved-signer",
  "artifactId": "independently-approved-immutable-artifact-id"
}
```

Use private local profile permissions. There is no installed production signer,
release selection or enabled configuration. After the first authenticated server config on each connection, the daemon
checks exact pairing API/agent identity, 1–16 distinct project IDs, the signature,
independent artifact pin, current OS/architecture, executable hash/length and
pinned Deno/Pack versions through the existing release verifier. Only then does
it advertise Pack/core/runtime versions and the approved projects. Backend still
checks the authenticated pairing's actual project ownership and filters roster
visibility. A matching `runner.registered` acknowledgement is logged separately
from socket connectivity; a refusal or mismatched acknowledgement is unavailable.
The acknowledgement is connection-local and re-verification occurs on reconnect.

This is an advertisement, not authorization, task admission, a lease, sandbox
attestation, executable readiness or saved completion. It adds no task claims or
Pack job handler and leaves Shape/chat/vision capability frames unchanged. Stop
the daemon before changing/removing approval or release files, then restart;
configuration is read at connection time, not watched during a connection.

### Offline pinned assignment/result boundary (prerequisite)

`pack-runtime-release run-assignment` consumes Backend #1069's private v1
assignment JSON and exact asset-free snapshot bytes through the same signed
runtime verifier and supervised worker used by `run-fixture`. It is not wired
to the paired daemon, queue, claim or completion API.

```sh
go run ./cmd/pack-runtime-release run-assignment \
  --binary <reviewed-portable-worker> --descriptor <signed-descriptor> \
  --platform <current-platform> --key-id <approved-key-id> \
  --public-key <independently-approved-public-key> --artifact-id <approved-id> \
  --input-directory <local-assignment-and-snapshot-directory> \
  --principal user:caller-a --approval <independent-current-approval.json>
```

The input directory contains `assignment.json` and `snapshot.json`. The separate
operator-approved JSON contains exactly `{ "fence": ..., "input": ... }` matching
the current assignment. Approve that file independently; copying queued metadata
into it does not establish authority. There is no default approval, production
signer or configured runtime. The fence pins job/attempt/lease/agent/runtime ID and
expiry; input pins user/project/Pack/saved numeric version/snapshot/hash/byte size.
The runtime ID must equal the independently selected signed descriptor artifact.
The caller must be the exact user; company tasks, assets, skills and saves remain
unsupported. Version zero is valid, but the numeric version must be explicit.

Before execution, the bounded task is checked against those pins, including its
numeric artifact revision and decimal-string resource revision. The exact saved
bytes must match both hash and length. The deadline is the earlier of lease
expiry and the existing five-second supervisor wall limit. The existing Deno
worker also terminates its isolate at three seconds. Input metadata/snapshot and
result limits remain 64 KiB/16 MiB/64 KiB; the complete outer result shares the
64 KiB result limit. Empty environment, relative job read permission, bounded
stdout/stderr, process reaping, detached inputs and cleanup reuse the existing
supervisor. This adds temporary detached input copies, not an OS memory limit or
sandbox attestation; hard process memory/container policy is still outstanding.

Success echoes exact fence/input plus the unchanged ai-chat v1
`waiting_for_input` result with one `readOnly` receipt. It claims no save or final
readiness. Local approval is not live authorization, a durable lease check or a
completion CAS. A future authenticated transport must independently revalidate
actor/resource access, current snapshot/attempt/expiry, release approval and
atomic settlement. No production job dispatch or registration behavior changes.
Historical offline fixtures without an optional artifact revision remain valid;
when supplied, the numeric artifact revision must match their scope.

### Explicit paired HTTP known-job command

`dtx-agent pack-http-fixture --policy <independent-policy.json>` exercises one
known job against the private Backend Pack HTTP controller. It
requires an explicit isolated `DTX_AGENT_CONFIG_DIR`, its existing paired
`config.json`, and independently approved `pack-runner.json` signed-runtime
selection. A literal loopback API origin remains the default. To select the
project's canonical HTTPS API, an operator must also pass
`--approve-api https://api.deltatronix.io`, exactly matching the isolated profile.
The existing canonical `defaultAPI` owns that hostname. Other remote hosts/ports,
alternate paths, URL credentials/query/fragments, redirects and environment
proxies are refused. The command requires an independently enabled Backend policy
for the selected contract.

The local policy shape is `{ "jobId": "known-job", "attempt": 1, "input": ... }`,
where `input` contains the independently approved user/project/Pack, explicit
saved numeric version, snapshot ID, SHA-256 and raw byte size from the v1 wire.
The project must also appear in the local runner approval. No request or server
response can select a new runtime, signer, actor, resource or saved input.

The command uses the existing paired Bearer token to claim only that job, checks
its exact input/job/attempt/agent/runtime and live lease, fetches bounded exact
snapshot bytes, and verifies measured length/hash. Input requests ask for
`Accept-Encoding: identity`; automatic decompression is disabled, unexpected
content coding is refused, and private responses must say `no-store`. A known
transport length must match. Chunked/unknown length is accepted only after a
bounded read proves the same exact raw byte count and SHA-256; headers alone are
never byte proof. It renews once and adopts only
the same identity/lease with a nonshortened, bounded live expiry. The existing
`RunAssignment` supervisor then produces the read-only result. The command posts
it once with `X-Pack-Lease`, and prints it only after the server returns 204.
Claim/result requests are never automatically retried. A network error can leave
a claimed job requiring the existing server lease-expiry/recovery owner; this
command adds no retry/lease state machine or automatic re-enqueue.

Contract 1 uses the existing approval and `/compute/pack-jobs/{jobId}` route.
For contract 2, put a separate `pack-runner-v2.json` in the same isolated
profile. Use the same approval fields and a signed V2 descriptor for Deno 2.9.8
and the current host platform. Pack core 0.1.5 uses reviewed worker-host commit
`6ddf7fdf3bfd71b701e7db2088d82e2c0bc089a6` for asset-free evaluation. Pack core
0.1.6 with reviewed worker-host commit `95afac14d53f5389f7304e247c682a04aabe823d`
supports retained reference clearance. The reviewed 0.1.6 tuple with
`aaf3d8d925cdf8c7197ae3ed9a62d1a6d34f34ab` also supports saved SVG/DXF evaluation.
Pack core 0.1.8 with reviewed worker-host commit
`a58661454d5465b884d9c0edcc271abd19e16074` supports both and adds artwork finish
diagnostics.
The operator supplies the independently approved public key, signer ID, and
exact `pack-readonly-v2-<SHA256>` artifact ID.
Use [offline Pack runtime release review](#offline-pack-runtime-release-review-prerequisite)
with the explicit contract 2 selection to sign or verify the local executable.

```sh
dtx-agent pack-http-fixture --contract-version 2 --policy <independent-policy.json>
```

The explicit version and verified local profile choose `/compute/pack-jobs/v2/{jobId}`.
The V2 supervisor gives the reviewed worker the validated current fence and
input, then checks the exact structured result before posting under the renewed
lease deadline. An optional `input.references` manifest binds up to eight saved
reference operations by index, type, SHA-256, and byte count. The Companion
fetches each exact reference through the paired lease before renewal, with
limits of 8 MiB per reference and 16 MiB total. It stages the verified bytes
in the worker's private job directory. A measured row must match a declared
operation and a solved, calibrated cavity.

For a saved SVG or DXF import, `input.dieline` binds the saved asset ID,
SHA-256 and exact byte count. The Companion fetches the dieline under the same
lease and stages it as `job/dieline.bin`. The dieline limit is 10 MiB and the
snapshot plus all sidecars are limited to 32 MiB.

The paired WebSocket continues to use the contract 1 advertisement. The
explicit command processes one known job under its approved lease.

### Optional automatic paired Pack V2

On macOS and Linux, the paired Companion can consume queued structured Pack
evaluations for one approved actor, project, Pack, device and signed runtime.
An operator independently creates `pack-runner-v2-auto.json` in the pairing
profile. Use the same signed-release approval fields as `pack-runner-v2.json`,
with one entry in `projectIds`, `catalogVersion` set to `2`, and the approved
`userId` and `packId`. For example:

```json
{
  "catalogVersion": 2,
  "apiUrl": "https://api.deltatronix.io",
  "agentId": "your-exact-paired-agent-id",
  "userId": "your-approved-user-id",
  "projectIds": ["your-approved-project-id"],
  "packId": "your-approved-pack-id",
  "binary": "/absolute/reviewed/pack-readonly",
  "descriptor": "/absolute/reviewed/descriptor.json",
  "publicKey": "/absolute/independently-approved/public.pem",
  "keyId": "independently-approved-signer",
  "artifactId": "independently-approved-pack-readonly-v2-artifact-id"
}
```

The Backend also needs its independent scope and an active Pack MCP read grant.
After the paired session is configured, an idle Companion looks up one queued
job at a time. It checks the separately fetched current Backend approval
against the local scope before claiming the job and holds its usual job slot
through execution and submission. A disconnected session cancels its worker.
On reconnect the Companion re-verifies the configured release and checks for
unclaimed work. An expired claimed attempt is reconciled by Backend.
Restart the Companion after changing or removing the local approval.

## Paired Pack foam fabrication

The paired Agent reads `pack-foam-runner.json` from its existing config directory
after the authenticated gateway config arrives. An installer supplies independent
approval for exactly one `apiUrl`, `agentId`, `projectId`, `packId`, `artifactId`,
`keyId`, absolute `publicKey` path, and absolute `runtimeDir`. The normal paired
profile accepts the canonical API. An explicit `DTX_AGENT_CONFIG_DIR` also
accepts a numeric loopback URL for disposable testing. The runtime directory contains the signed
`descriptor.json`, `pack-foam` and `replicad_single.wasm`. The Agent verifies the
separate release key and both runtime files before handing the capsule saved
bytes. Without this profile foam stays disabled.

The action uses `pack.fabricate_foam_zip` and the dedicated paired Backend
lease routes. The selected signed artifact determines the contract. V1 accepts
the existing saved Foam inputs. V2 claims send the independently approved runtime
ID and accept exact saved SVG or DXF bytes, up to one PCB, and up to one Shape.
The Agent checks the size and SHA-256 of every staged input and verifies that the
dependency manifest matches at renewal and publication. The snapshot and all
dependencies together are limited to 32 MiB.

The Agent launches the capsule in the Linux arm64 cgroup v2 container with
network disabled, read-only inputs, and a private output mount. The guest
requests current authority over standard I/O. Only the Agent sees the pairing
token. It checks the resulting ZIP and submits it once to the Backend's private
artifact owner. Expiry, loss of pairing, or rejected renewal removes the
container and its scratch files.

The opt-in `TestPackFoamRealCapsule` and `TestPackFoamV2RealCapsule` checks use a
loopback server and disposable signing key. Set `DTX_TEST_PACK_FOAM_CAPSULE` and
`DTX_TEST_PACK_FOAM_FIXTURES` for V1, or `DTX_TEST_PACK_FOAM_V2_CAPSULE` and
`DTX_TEST_PACK_FOAM_V2_FIXTURES` for V2, to the exact local capsule and prepared
fixtures. Run `go test -tags headless -run '^TestPackFoam'` with the pinned native
base image and Linux arm64 cgroup v2 controls.
