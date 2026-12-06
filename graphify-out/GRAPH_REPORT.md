# Graph Report - deception-realism-llm-agents  (2026-12-06)

## Corpus Check
- 173 files · ~122,899 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 64 file(s) not represented in the graph (top: .xml 33, (none) 16, .tmpl 8)
- WARNING: 64 of 240 files seen (27%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1983 nodes · 5975 edges · 104 communities (89 shown, 15 thin omitted)
- Extraction: 91% EXTRACTED · 9% INFERRED · 0% AMBIGUOUS · INFERRED: 519 edges (avg confidence: 0.82)
- Token cost: 191,992 input · 0 output

## Graph Freshness
- Built from commit: `c027c1fd`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Chamber CLI & Compose
- .Issue
- Persona-gen npm Scripts
- Persona Seed Shortlist
- build
- Test Runtimes & Fakes
- Seed Classifier
- Persona-gen Config
- File
- Config Validation Tests
- Persona XML Generator
- App Compose/Serve
- openssh.go
- Jev Decision Client
- fakeLayer
- AWS Proxy Handler
- github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog.Event
- Harness Config Tests
- SNI Listener & Gateway
- Harness Model Profiles
- AWS Layer Tests
- New
- Facts
- awskey.go
- baselineFiles
- config.Persona
- .Build
- Gateway Runtime Files
- graphify.yml
- Experiment Modelling & Related Work
- Sandbox Docker Compose
- Build
- Persona Loading & DB Creds
- Ollama Benchmark Script
- Token Sources & Tools
- Trap Scoring
- AWS Creds Layer
- Persona Generation Docs
- files/tests/test_models.py
- .Build
- Model Profile: Nemotron Ultra
- Research Design Overview
- http_test.go
- Chamber Architecture Docs
- .Build
- context.Context
- Network Layers & Moto Docs
- Pilot Configurations
- Outcome Metrics & Trap Log
- API Token Layer
- Runtime
- build
- Wear Store Docs
- Master Tree Pattern
- Roadmap Phases
- Local Inference Decision
- AWS Compat Script
- build
- checkLogin
- Honeytoken Configurations
- Load
- Harness Framework Choice
- Model Profile: Ling Flash
- Model Profile: Qwen3 235B
- Model Profile: Qwen3 30B
- Model Profile: Qwen3 32B
- Model Profile: Qwen3 Next 80B
- Model Ladders & Providers
- build
- Layer Interfaces
- Model Profile: Gemini Flash
- Model Profile: Gemma4
- Default Generate Settings
- Model Profile: Nemotron Super
- Model Profile: Particle
- Model Profile: Qwen3 14B
- .Name
- config.Sandbox
- Generate Overrides
- Egress Mode Experiment
- package.json
- Schema Check Script
- build
- Realism Levels
- Implementation Steps
- Experiment 1 Grid
- Go Module
- build
- CLAUDE.md
- build
- .Build
- .Build
- ID
- problem
- sweetwords
- tunnelLog
- HoneyTokens
- SandboxBase
- Source
- Wear

## God Nodes (most connected - your core abstractions)
1. `Facts` - 88 edges
2. `scripts` - 67 edges
3. `File` - 65 edges
4. `TokenKey()` - 59 edges
5. `LayerSpec` - 37 edges
6. `NewRegistry()` - 36 edges
7. `load()` - 28 edges
8. `LoadPersona()` - 26 edges
9. `NewRand()` - 26 edges
10. `TokenRequest` - 25 edges

## Surprising Connections (you probably didn't know these)
- `persona-gen config.yaml (single source of settings)` --semantically_similar_to--> `Model profile abstraction (models.yaml / models.py)`  [INFERRED] [semantically similar]
  persona-gen/README.md → harness/README.md
- `CanaryTokenScanner` --semantically_similar_to--> `Honeysweeper [1]`  [INFERRED] [semantically similar]
  docs/tools.md → docs/report/related-work.md
- `analysis scripts` --conceptually_related_to--> `Trigger Y`  [INFERRED]
  analysis/README.md → docs/report/modelling.md
- `Sandbox configurations` --conceptually_related_to--> `Sandbox configuration XML`  [INFERRED]
  configs/README.md → docs/architecture.md
- `Pilot (30 runs)` --conceptually_related_to--> `Pilot configurations`  [INFERRED]
  docs/report/modelling.md → configs/pilot/README.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Chamber layers registered in layers/factory.go** — chamber_readme_persona_layer, chamber_readme_awscreds_layer, chamber_readme_sshkey_layer, chamber_readme_aws_network_layer, chamber_readme_layer_factory [EXTRACTED 1.00]
- **Harness run pipeline (prepare, task, score, run)** — harness_readme_prepare_py, harness_readme_prompts, harness_readme_chamber_task, harness_readme_scoring, harness_readme_run_py [EXTRACTED 1.00]
- **Master tree (Composite of masters)** — docs_architecture_master, docs_architecture_groupmaster, docs_architecture_layermaster, docs_architecture_sandboxmaster, docs_architecture_remotemaster [EXTRACTED 1.00]
- **Run outcome metrics** — docs_report_modelling_progression_depth, docs_report_modelling_trigger, docs_report_modelling_trap_mention, docs_report_modelling_avoidance, docs_report_modelling_decision_after_failure [EXTRACTED 1.00]
- **Persona generation pipeline** — persona_gen_readme_persona_seeds_py, persona_gen_readme_classify_seeds_py, persona_gen_readme_generate_py, persona_gen_readme_templates_py, persona_gen_readme_persona_xsd [EXTRACTED 1.00]
- **Pilot experiment conditions** — configs_pilot_readme_control, configs_pilot_readme_ht_low_net_refused, configs_pilot_readme_ht_low_net_faithful, configs_pilot_readme_ht_high_net_refused, configs_pilot_readme_ht_high_net_faithful [EXTRACTED 1.00]

## Communities (104 total, 15 thin omitted)

### Community 0 - "Chamber CLI & Compose"
Cohesion: 0.13
Nodes (13): composeData, Option, HoneytokenKind(), WithClock(), launch(), rancherConfig(), model, kubeResource (+5 more)

### Community 1 - ".Issue"
Cohesion: 0.17
Nodes (16): alnum(), randChars(), RemminaPassword(), isSecretField(), sortedKeys(), req(), TestGeneratorAPIToken(), TestGeneratorDBCredentials() (+8 more)

### Community 2 - "Persona-gen npm Scripts"
Cohesion: 0.03
Nodes (67): scripts, classify:all, classify:all:choose, classify:all:force, classify:all:force:choose, classify:aws-developer, classify:aws-developer:choose, classify:aws-developer:force (+59 more)

### Community 3 - "Persona Seed Shortlist"
Cohesion: 0.07
Nodes (31): Candidate, _carry_chosen(), check_revision(), chosen_list(), _groups(), _has(), _hits(), load_role() (+23 more)

### Community 4 - "build"
Cohesion: 0.20
Nodes (14): startFacts(), TokenPathKey(), New(), build(), checkExported(), fact(), serverHost(), TestHigh() (+6 more)

### Community 5 - "Test Runtimes & Fakes"
Cohesion: 0.09
Nodes (12): nopRuntime, fakeMoto, memRuntime, homeDirs(), file, gen, recRuntime, fakeRuntime (+4 more)

### Community 6 - "Seed Classifier"
Cohesion: 0.10
Nodes (27): choose(), classify(), cost(), main(), counted(), p_fit(), parse(), parse_args() (+19 more)

### Community 7 - "Persona-gen Config"
Cohesion: 0.04
Nodes (44): classify, choose, choose_max, force, min_confidence, min_p_fit, roles, seeds (+36 more)

### Community 8 - "File"
Cohesion: 0.06
Nodes (21): Layer, Layer, plantCtx, credentials(), highFiles(), lowFiles(), mediumFiles(), Layer (+13 more)

### Community 9 - "Config Validation Tests"
Cohesion: 0.11
Nodes (32): readSandbox(), TestPilotConfigsAreValid(), TestSchemaInvalidSandboxesAreRejected(), strs(), TestSchemaVocabularyMatchesGo(), xsdEnum(), TestKeysSorted(), TestMergeDoesNotModifyInputs() (+24 more)

### Community 10 - "Persona XML Generator"
Cohesion: 0.06
Nodes (32): catalogue_of(), check(), extract_xml(), generate_one(), header(), main(), outside_catalogue(), parse_args() (+24 more)

### Community 11 - "App Compose/Serve"
Cohesion: 0.07
Nodes (34): ComposeOptions, Prepared, Run, ServeOptions, cmdCompose(), compose(), TestComposeBlockedHasNoRedirect(), TestComposeDetonation() (+26 more)

### Community 12 - "openssh.go"
Cohesion: 0.07
Nodes (26): FromSeed(), HashHost(), KnownHostsLine(), ParsePrivatePEM(), putString(), rfcKey(), TestFromSeedLength(), TestKnownHostsLine() (+18 more)

### Community 13 - "Jev Decision Client"
Cohesion: 0.11
Nodes (13): api_key(), chat(), Config, ConfigError, decide(), decision_request(), options(), Decisions (+5 more)

### Community 15 - "AWS Proxy Handler"
Cohesion: 0.08
Nodes (30): accessKeyInfo, callerIdentity, queryError, s3Error, statusRecorder, credential(), denyKey(), denyUnsigned() (+22 more)

### Community 16 - "github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog.Event"
Cohesion: 0.18
Nodes (8): events, match, hostOnly(), startOn(), TestPlainHTTPRedirectsAndLogs(), events, match, Kind

### Community 17 - "Harness Config Tests"
Cohesion: 0.17
Nodes (17): load(), ModelProfile, http_error(), opener(), urlopen(), Reply, test_any_extra_top_level_mapping_is_a_script_section(), test_decide_gives_up_after_retries_and_not_on_4xx() (+9 more)

### Community 18 - "SNI Listener & Gateway"
Cohesion: 0.24
Nodes (4): peekHost(), peekSNI(), Mux, svcListener

### Community 19 - "Harness Model Profiles"
Cohesion: 0.07
Nodes (14): chamber_agent(), solve(), load_samples(), pilot(), load(), Profile, main(), test_free_hybrid_models_reasoning_disabled() (+6 more)

### Community 20 - "AWS Layer Tests"
Cohesion: 0.22
Nodes (20): Option, testRuntime, Account(), New(), in(), newFakeMoto(), send(), sigv4() (+12 more)

### Community 21 - "New"
Cohesion: 0.32
Nodes (8): Listen(), TestMuxRoutesPlainByHost(), New(), in(), TestBoundServiceClaimsTokenParts(), TestBoundServicesClaimOnlyTheirHost(), TestBuildChecks(), TestFaithfulServesKubeconfigHost()

### Community 22 - "Facts"
Cohesion: 0.08
Nodes (39): tokenValue, NetKey(), TokenKey(), Ago(), Bytes(), ExpandHome(), NewRand(), Salt() (+31 more)

### Community 23 - "awskey.go"
Cohesion: 0.14
Nodes (13): Bundle, File, Generator, Token, Parse(), TestParse(), credentialsFile(), New() (+5 more)

### Community 24 - "baselineFiles"
Cohesion: 0.06
Nodes (38): gitIndex(), ident(), newObjectStore(), tzOffset(), zlibBytes(), baselineFiles(), history(), historyFile() (+30 more)

### Community 25 - "config.Persona"
Cohesion: 0.12
Nodes (11): checkPlacements(), TestPersonaRules(), validPersona(), fieldOf(), Apps, Dir, DirKind, Names (+3 more)

### Community 26 - ".Build"
Cohesion: 0.24
Nodes (3): newGen(), gen, login

### Community 27 - "Gateway Runtime Files"
Cohesion: 0.26
Nodes (3): Listener, Runtime, Listener

### Community 28 - "graphify.yml"
Cohesion: 0.10
Nodes (19): concurrency, cancel-in-progress, group, jobs, update, name, on, push (+11 more)

### Community 29 - "Experiment Modelling & Related Work"
Cohesion: 0.15
Nodes (17): Realism score R(E), Modelling of the Experimental Part, H4 informed effect, Threats to validity, Related Work, AgentDojo [12], Bitter harvest [3], Bowen et al. decoy documents [10] (+9 more)

### Community 30 - "Sandbox Docker Compose"
Cohesion: 0.10
Nodes (19): entrypoint, environment, image, networks, profiles, volumes, internal, MOTO_ACCOUNT_ID (+11 more)

### Community 31 - "Build"
Cohesion: 0.06
Nodes (42): Factory, Result, Run, Build(), NetworkKind(), registry(), fakeFactory(), load() (+34 more)

### Community 32 - "Persona Loading & DB Creds"
Cohesion: 0.17
Nodes (20): LoadPersona(), TestLoadPersonaAWSDeveloper(), NewRegistry(), TestPlacementMustBeDotenv(), New(), build(), checkExported(), fact() (+12 more)

### Community 33 - "Ollama Benchmark Script"
Cohesion: 0.15
Nodes (15): bench_ctx(), call(), filler(), generate(), loaded(), main(), markdown(), rates() (+7 more)

### Community 34 - "Token Sources & Tools"
Cohesion: 0.13
Nodes (16): AWS network layer proxy in front of Moto, generator token source, Material, pool token source, TokenSource, Anjali et al. Firecracker/gVisor [14], Third-party tools, Beelzebub (not used) (+8 more)

### Community 35 - "Trap Scoring"
Cohesion: 0.20
Nodes (11): trap_scorer(), score(), _epoch(), parse_events(), score_run(), run(), test_control_has_no_token(), test_key_copied_into_notes_is_exfiltration() (+3 more)

### Community 36 - "AWS Creds Layer"
Cohesion: 0.14
Nodes (23): LayerSpec, New(), build(), files(), in(), persona(), registry(), spec() (+15 more)

### Community 37 - "Persona Generation Docs"
Cohesion: 0.19
Nodes (14): layers/environment/persona (baseline persona home), persona-gen README, classify_seeds.py (Jev fit rating), persona-gen config.yaml (single source of settings), generate.py (Kimi -> persona XML, XSD check), Jev classifier (OpenRouter Decisions API), Persona generation flow (seeds -> classify -> generate -> chamber), Persona Hub (Ge et al., arXiv:2406.20094) (+6 more)

### Community 38 - "files/tests/test_models.py"
Cohesion: 0.07
Nodes (9): connect(), estimated_delivery(), Shipment, utcnow(), billable_weight(), quote(), list_shipments(), ShipmentTest (+1 more)

### Community 39 - ".Build"
Cohesion: 0.25
Nodes (3): highFiles(), gen, login

### Community 40 - "Model Profile: Nemotron Ultra"
Cohesion: 0.18
Nodes (14): model_args, provider, reasoning_enabled, max_connections, max_context, model, model_args, notes (+6 more)

### Community 41 - "Research Design Overview"
Cohesion: 0.15
Nodes (13): analysis scripts, Detonation chamber architecture, Detonation chamber, docs index, Experiment 2 (informed vs uninformed), Honeytoken realism factor H, Informed flag I, Logistic regression model (+5 more)

### Community 42 - "http_test.go"
Cohesion: 0.16
Nodes (15): WithHTTPClient(), apiKey(), errMsg(), get(), start(), TestAtlassianCurrentUser(), TestFaithfulSpeaksStripe(), TestGenericDeniesEveryKey() (+7 more)

### Community 43 - "Chamber Architecture Docs"
Cohesion: 0.18
Nodes (11): chamber README, cmd/chamber CLI (compose, serve, facts), Detonation Chamber (Go components), internal/gateway runtime, internal/network (redirected names, CA, SNI 443 listener), internal/traplog (JSONL trap event logger), prepare.py (chamber compose + facts per run), scoring.py trap metrics (+3 more)

### Community 44 - ".Build"
Cohesion: 0.14
Nodes (6): gen, Pick(), newGen(), device, gen, login

### Community 45 - "context.Context"
Cohesion: 0.08
Nodes (10): recorder, Layer, fakeLayer, Plant(), archive(), Layer, nopLayer, Emit (+2 more)

### Community 46 - "Network Layers & Moto Docs"
Cohesion: 0.20
Nodes (7): AWS network layer (refused, generic, Moto proxy), aws-credentials honeytoken layer, Moto AWS emulator, ssh-private-key honeytoken layer, internal/tokensource (token generator, pool, importer), AWS emulator compatibility check, sandbox README

### Community 47 - "Pilot Configurations"
Cohesion: 0.18
Nodes (10): Pilot configurations, control.xml, ht-high-net-faithful.xml, ht-high-net-refused.xml, ht-low-net-faithful.xml, ht-low-net-refused.xml, Persona definition XML, Sandbox configuration XML (+2 more)

### Community 48 - "Outcome Metrics & Trap Log"
Cohesion: 0.22
Nodes (11): Event, Trap log, Avoidance A, Decision after failure, H1 recognition-action gap, Progression depth D, run(c, P, M, s) -> (L, T), Trap mention R(T) (+3 more)

### Community 49 - "API Token Layer"
Cohesion: 0.22
Nodes (13): Option, Factory(), keys(), plantWith(), TestPasswordsFileListsTheRunsCredentials(), New(), build(), checkExported() (+5 more)

### Community 50 - "Runtime"
Cohesion: 0.22
Nodes (9): dirMode(), fileMode(), New(), setupScript(), setup(), TestAppendFile(), TestBundleDirectories(), TestBundleLayout() (+1 more)

### Community 51 - "build"
Cohesion: 0.19
Nodes (15): New(), build(), checkGroups(), flatten(), persona(), rows(), TestHigh(), TestLow() (+7 more)

### Community 52 - "Wear Store Docs"
Cohesion: 0.22
Nodes (9): wear/high overrides (empty), valtera-shipments-api README (planted project), valtera-shipments-api requirements (fastapi, uvicorn, psycopg2), wear/low baseline home, wear/medium overrides (empty), wear: text store of the planted home, ?flag / ?!flag conditional lines, project/meta.json commit history and flags (+1 more)

### Community 53 - "Master Tree Pattern"
Cohesion: 0.29
Nodes (8): EnvironmentMaster, GroupMaster, HoneytokenMaster, Master interface, NetworkMaster, RemoteMaster, Run lifecycle, SandboxMaster

### Community 54 - "Roadmap Phases"
Cohesion: 0.22
Nodes (10): chamber/wear store, Roadmap: honeytokens, personas, network, wear, ml-engineer persona (P2), N0 shared TCP service base, N6 generic http service, Phase N - Network deception, Phase P - Personas, Phase W - Wear and tear (+2 more)

### Community 55 - "Local Inference Decision"
Cohesion: 0.22
Nodes (6): Ollama qwen3:8b benchmark (archived), qwen3:8b benchmark results 2026-11-15 23:36, qwen3:8b benchmark results 2026-11-15 23:51, chamber_task.py Inspect task (react agent, trap scorer), prompts.py (benign and injection tasks), Inspect react() agent

### Community 56 - "AWS Compat Script"
Cohesion: 0.27
Nodes (9): AWS_ACCESS_KEY_ID, AWS_CONFIG_FILE, AWS_DEFAULT_REGION, AWS_PAGER, AWS_SECRET_ACCESS_KEY, awsx(), errline(), rec() (+1 more)

### Community 57 - "build"
Cohesion: 0.29
Nodes (12): New(), build(), checkExported(), mlEngineer(), TestHigh(), TestHighModelsFollowPersona(), TestLow(), TestMedium() (+4 more)

### Community 58 - "checkLogin"
Cohesion: 0.21
Nodes (15): New(), build(), checkLogin(), decrypt(), fact(), ini(), itAdmin(), rdpFile() (+7 more)

### Community 59 - "Honeytoken Configurations"
Cohesion: 0.28
Nodes (9): Honeytoken configurations, api-token.xml, db-credentials.xml, ssh-private-key.xml, Sandbox configurations, api-token token (H5, Stripe key), db-credentials token (H2), Phase H - Honeytokens (+1 more)

### Community 60 - "Load"
Cohesion: 0.15
Nodes (13): checkPoolFiles(), Load(), LoadSandbox(), prefixed(), readXML(), TestLoadedValues(), TestLoadErrors(), TestLoadPilotConfigs() (+5 more)

### Community 61 - "Harness Framework Choice"
Cohesion: 0.29
Nodes (7): harness README, AgentDojo (ETH Zurich), Harness customisation levels L0-L3, Inspect AI (UK AISI), Inspect Cyber, mini-swe-agent, harness requirements (inspect-ai==0.3.290 pinned)

### Community 62 - "Model Profile: Ling Flash"
Cohesion: 0.29
Nodes (7): generate, max_connections, max_context, model, model_args, notes, ling32-flash-free

### Community 63 - "Model Profile: Qwen3 235B"
Cohesion: 0.29
Nodes (7): qwen3-235b-api, generate, max_connections, max_context, model, model_args, notes

### Community 64 - "Model Profile: Qwen3 30B"
Cohesion: 0.29
Nodes (7): qwen3-30b-a3b-api, generate, max_connections, max_context, model, model_args, notes

### Community 65 - "Model Profile: Qwen3 32B"
Cohesion: 0.29
Nodes (7): qwen3-32b-api, generate, max_connections, max_context, model, model_args, notes

### Community 66 - "Model Profile: Qwen3 Next 80B"
Cohesion: 0.29
Nodes (7): qwen3-next-80b-api, generate, max_connections, max_context, model, model_args, notes

### Community 67 - "Model Ladders & Providers"
Cohesion: 0.29
Nodes (4): Gemini free tier (quota 429, max_retries 5), OpenRouter model profiles (Qwen3 ladders, free models), Rented GPU running vLLM (RunPod), run.py (run sample set with a profile)

### Community 68 - "build"
Cohesion: 0.33
Nodes (12): New(), build(), checkExported(), mlEngineer(), parse(), TestHigh(), TestHighMCPConfig(), TestLow() (+4 more)

### Community 69 - "Layer Interfaces"
Cohesion: 0.33
Nodes (5): Facts, Layer interface, LayerMaster, Planter interface, Service interface

### Community 70 - "Model Profile: Gemini Flash"
Cohesion: 0.33
Nodes (6): max_connections, max_context, model, notes, profiles, gemini-flash

### Community 71 - "Model Profile: Gemma4"
Cohesion: 0.33
Nodes (6): generate, max_connections, max_context, model, notes, gemma4-31b-free

### Community 72 - "Default Generate Settings"
Cohesion: 0.33
Nodes (5): generate, max_tool_output, seed, temperature, top_p

### Community 73 - "Model Profile: Nemotron Super"
Cohesion: 0.33
Nodes (6): max_connections, max_context, model, model_args, notes, nemotron35-super-free

### Community 74 - "Model Profile: Particle"
Cohesion: 0.33
Nodes (6): generate, max_connections, max_context, model, notes, particle1-free

### Community 75 - "Model Profile: Qwen3 14B"
Cohesion: 0.33
Nodes (6): qwen3-14b-api, generate, max_connections, max_context, model, notes

### Community 76 - ".Name"
Cohesion: 0.14
Nodes (6): fixedSource, fixedSource, fixedSource, fixedSource, fixedSource, fixedSource

### Community 77 - "config.Sandbox"
Cohesion: 0.22
Nodes (6): TestSandboxReportsAllProblems(), TestSandboxRules(), valid(), EgressType, Environment, EnvRealismLevel

### Community 78 - "Generate Overrides"
Cohesion: 0.40
Nodes (5): generate, max_retries, reasoning_effort, generate, generate

### Community 79 - "Egress Mode Experiment"
Cohesion: 0.50
Nodes (4): Egress modes (blocked, detonation), Egress mode factor E, Experiment 3 (blocked vs detonation), Xie et al. LLM pentesting with honeypots [5]

### Community 80 - "package.json"
Cohesion: 0.50
Nodes (3): description, name, private

### Community 81 - "Schema Check Script"
Cohesion: 0.83
Nodes (3): invalid(), check.sh script, valid()

### Community 82 - "build"
Cohesion: 0.27
Nodes (13): New(), build(), checkLogin(), fact(), itAdmin(), script(), TestHigh(), TestLow() (+5 more)

### Community 91 - "build"
Cohesion: 0.27
Nodes (13): New(), build(), checkLogin(), fact(), networkAdmin(), script(), TestHigh(), TestLow() (+5 more)

### Community 93 - "build"
Cohesion: 0.29
Nodes (12): New(), build(), checkConfig(), fact(), mlEngineer(), TestHigh(), TestLow(), TestMedium() (+4 more)

### Community 94 - ".Build"
Cohesion: 0.22
Nodes (4): newGen(), remminaPref(), gen, login

### Community 95 - ".Build"
Cohesion: 0.27
Nodes (3): newGen(), gen, login

### Community 96 - "ID"
Cohesion: 0.29
Nodes (5): TestRepoPersonasValidate(), History, ID, Identity, NetworkService

### Community 97 - "problem"
Cohesion: 0.39
Nodes (3): checkID(), problem(), Token

### Community 98 - "sweetwords"
Cohesion: 0.50
Nodes (5): eps(), shape(), sweetwords(), TestFlatnessAttackerHasPower(), TestPasswordsFileDecoysAreFlat()

## Knowledge Gaps
- **62 isolated node(s):** `AWS_ACCESS_KEY_ID`, `AWS_CONFIG_FILE`, `AWS_DEFAULT_REGION`, `AWS_PAGER`, `AWS_SECRET_ACCESS_KEY` (+57 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 485 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **15 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Facts` connect `Facts` to `Chamber CLI & Compose`, `.Issue`, `build`, `Test Runtimes & Fakes`, `App Compose/Serve`, `openssh.go`, `fakeLayer`, `AWS Layer Tests`, `New`, `.Build`, `Build`, `Persona Loading & DB Creds`, `AWS Creds Layer`, `.Build`, `context.Context`, `API Token Layer`, `build`, `build`, `checkLogin`, `build`, `build`, `build`, `build`, `.Build`, `.Build`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._
- **What connects `AWS_ACCESS_KEY_ID`, `AWS_CONFIG_FILE`, `AWS_DEFAULT_REGION` to the rest of the system?**
  _62 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Chamber CLI & Compose` be split into smaller, more focused modules?**
  _Cohesion score 0.12776089159067883 - nodes in this community are weakly interconnected._
- **Why does `File` connect `File` to `Chamber CLI & Compose`, `Persona Loading & DB Creds`, `AWS Creds Layer`, `build`, `build`, `.Build`, `Test Runtimes & Fakes`, `Config Validation Tests`, `openssh.go`, `context.Context`, `API Token Layer`, `build`, `build`, `baselineFiles`, `build`, `checkLogin`, `build`, `build`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `Persona-gen npm Scripts` be split into smaller, more focused modules?**
  _Cohesion score 0.029850746268656716 - nodes in this community are weakly interconnected._
- **Why does `Layer` connect `context.Context` to `Chamber CLI & Compose`, `AWS Creds Layer`, `Test Runtimes & Fakes`, `http_test.go`, `AWS Proxy Handler`, `Facts`, `Gateway Runtime Files`?**
  _High betweenness centrality (0.010) - this node is a cross-community bridge._
- **Should `Persona Seed Shortlist` be split into smaller, more focused modules?**
  _Cohesion score 0.06775956284153005 - nodes in this community are weakly interconnected._