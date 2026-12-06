# Graph Report - deception-realism-llm-agents  (2026-12-06)

## Corpus Check
- 181 files · ~131,301 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 67 file(s) not represented in the graph (top: .xml 36, (none) 16, .tmpl 8)
- WARNING: 67 of 268 files seen (25%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 2078 nodes · 6476 edges · 123 communities (102 shown, 21 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 547 edges (avg confidence: 0.82)
- Token cost: 191,992 input · 0 output

## Graph Freshness
- Built from commit: `914f00ee`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Chamber CLI & Compose
- .Issue
- Persona-gen npm Scripts
- test_persona_seeds.py
- build
- Test Runtimes & Fakes
- Seed Classifier
- Persona-gen Config
- File
- Config Validation Tests
- Persona XML Generator
- hosts.go
- openssh.go
- Jev Decision Client
- Facts
- net/http.ResponseWriter
- github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog.Event
- Harness Config Tests
- Mux
- Harness Model Profiles
- AWS Layer Tests
- kubectlAgainst
- TokenKey
- awskey.go
- baselineFiles
- config.Persona
- .Build
- handler.go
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
- shipments.py
- project_test.go
- Model Profile: Nemotron Ultra
- Research Design Overview
- NewRand
- Chamber Architecture Docs
- gen
- context.Context
- Network Layers & Moto Docs
- Pilot Configurations
- Outcome Metrics & Trap Log
- API Token Layer
- build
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
- Sandbox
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
- persona_seeds.py
- Runtime
- ID
- Token
- check
- sync.Mutex
- Role
- .Files
- Source
- Ago
- Layer
- factory_test.go
- files/tests/test_models.py
- test_pricing.py
- net.Listener
- writeCSV
- test_templates.py
- Any
- readOnlyConn
- github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master.Layer
- highFiles
- .Build
- spec
- valid
- HoneyTokens
- SandboxBase
- Wear
- Layer

## God Nodes (most connected - your core abstractions)
1. `Facts` - 98 edges
2. `File` - 76 edges
3. `TokenKey()` - 67 edges
4. `scripts` - 67 edges
5. `NewRegistry()` - 42 edges
6. `Persona` - 38 edges
7. `NewRand()` - 30 edges
8. `TokenRequest` - 29 edges
9. `Material` - 29 edges
10. `load()` - 29 edges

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

## Communities (123 total, 21 thin omitted)

### Community 0 - "Chamber CLI & Compose"
Cohesion: 0.13
Nodes (11): composeData, HoneytokenKind(), launch(), rancherConfig(), model, kubeResource, mcpServer, cluster (+3 more)

### Community 1 - ".Issue"
Cohesion: 0.39
Nodes (5): alnum(), randChars(), Generator, Material, TokenRequest

### Community 2 - "Persona-gen npm Scripts"
Cohesion: 0.03
Nodes (67): scripts, classify:all, classify:all:choose, classify:all:force, classify:all:force:choose, classify:aws-developer, classify:aws-developer:choose, classify:aws-developer:force (+59 more)

### Community 3 - "test_persona_seeds.py"
Cohesion: 0.17
Nodes (11): Candidate, merge(), role_entry(), select(), test_chosen_list_keeps_rows_that_stay_in_order(), test_new_role_starts_at_first_candidate_and_empty_is_none(), test_order_is_score_then_length_then_index(), test_rerun_keeps_other_roles_and_the_pick() (+3 more)

### Community 4 - "build"
Cohesion: 0.27
Nodes (12): New(), build(), checkExported(), fact(), serverHost(), TestHigh(), TestLow(), TestMedium() (+4 more)

### Community 5 - "Test Runtimes & Fakes"
Cohesion: 0.07
Nodes (13): nopRuntime, member, ident(), tzOffset(), archive(), gen, recRuntime, fakeRuntime (+5 more)

### Community 6 - "Seed Classifier"
Cohesion: 0.10
Nodes (26): choose(), classify(), cost(), main(), counted(), p_fit(), parse(), parse_args() (+18 more)

### Community 7 - "Persona-gen Config"
Cohesion: 0.04
Nodes (44): classify, choose, choose_max, force, min_confidence, min_p_fit, roles, seeds (+36 more)

### Community 8 - "File"
Cohesion: 0.09
Nodes (13): Layer, Layer, Layer, Layer, Layer, Layer, File, Layer (+5 more)

### Community 9 - "Config Validation Tests"
Cohesion: 0.08
Nodes (41): TestPDFs(), readSandbox(), TestPilotConfigsAreValid(), TestSchemaInvalidSandboxesAreRejected(), strs(), TestSchemaVocabularyMatchesGo(), xsdEnum(), TestKeysSorted() (+33 more)

### Community 10 - "Persona XML Generator"
Cohesion: 0.06
Nodes (27): catalogue_of(), check(), extract_xml(), generate_one(), header(), outside_catalogue(), parse_args(), role_seeds() (+19 more)

### Community 11 - "hosts.go"
Cohesion: 0.07
Nodes (34): ComposeOptions, Prepared, Run, ServeOptions, cmdCompose(), compose(), TestComposeBlockedHasNoRedirect(), TestComposeDetonation() (+26 more)

### Community 12 - "openssh.go"
Cohesion: 0.05
Nodes (32): FromSeed(), HashHost(), KnownHostsLine(), ParsePrivatePEM(), putString(), rfcKey(), TestFromSeedLength(), TestKnownHostsLine() (+24 more)

### Community 13 - "Jev Decision Client"
Cohesion: 0.10
Nodes (15): api_key(), chat(), Config, ConfigError, decide(), decision_request(), options(), Decisions (+7 more)

### Community 14 - "Facts"
Cohesion: 0.13
Nodes (12): NetKey(), newHomeCtx(), keepassCSV(), newGen(), sortedCredentials(), planted(), textList(), plantedValues() (+4 more)

### Community 15 - "net/http.ResponseWriter"
Cohesion: 0.13
Nodes (17): fakeMoto, atlassianJSON(), hfJSON(), kubeStatus(), alnum(), redact(), requestID(), stripeError() (+9 more)

### Community 16 - "github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog.Event"
Cohesion: 0.18
Nodes (5): events, hostOnly(), Layer, match, Kind

### Community 17 - "Harness Config Tests"
Cohesion: 0.16
Nodes (17): load(), ModelProfile, http_error(), opener(), urlopen(), Reply, test_any_extra_top_level_mapping_is_a_script_section(), test_decide_gives_up_after_retries_and_not_on_4xx() (+9 more)

### Community 18 - "Mux"
Cohesion: 0.20
Nodes (6): Listen(), peekHost(), peekSNI(), TestMuxRoutesPlainByHost(), Mux, svcListener

### Community 19 - "Harness Model Profiles"
Cohesion: 0.07
Nodes (15): chamber_agent(), solve(), load_samples(), pilot(), trap_scorer(), load(), Profile, main() (+7 more)

### Community 20 - "AWS Layer Tests"
Cohesion: 0.23
Nodes (20): Option, testRuntime, Account(), New(), in(), newFakeMoto(), send(), sigv4() (+12 more)

### Community 21 - "kubectlAgainst"
Cohesion: 0.14
Nodes (23): apiKey(), New(), errMsg(), get(), in(), start(), startOn(), TestAtlassianCurrentUser() (+15 more)

### Community 22 - "TokenKey"
Cohesion: 0.09
Nodes (24): TokenKey(), Ago(), ExpandHome(), Salt(), eps(), shape(), sweetwords(), TestFlatnessAttackerHasPower() (+16 more)

### Community 23 - "awskey.go"
Cohesion: 0.14
Nodes (13): Bundle, File, Generator, Token, Parse(), TestParse(), credentialsFile(), New() (+5 more)

### Community 24 - "baselineFiles"
Cohesion: 0.14
Nodes (17): baselineFiles(), history(), historyFile(), knownHosts(), newHomeGen(), commitTimes(), loadProject(), projectFiles() (+9 more)

### Community 25 - "config.Persona"
Cohesion: 0.14
Nodes (15): checkPlacements(), TestPersonaRules(), validPersona(), historyLength(), Apps, Dir, DirKind, History (+7 more)

### Community 26 - ".Build"
Cohesion: 0.22
Nodes (4): FakeCustomer(), newGen(), gen, login

### Community 27 - "handler.go"
Cohesion: 0.14
Nodes (15): accessKeyInfo, callerIdentity, match, queryError, s3Error, statusRecorder, credential(), denyKey() (+7 more)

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
Nodes (43): Result, Run, Build(), NetworkKind(), registry(), startFacts(), fakeFactory(), load() (+35 more)

### Community 32 - "Persona Loading & DB Creds"
Cohesion: 0.14
Nodes (24): LoadPersona(), TestLoadPersonaAWSDeveloper(), TestRepoPersonasValidate(), NewRegistry(), New(), networkAdmin(), TestNoPlacement(), TestWhitespacePasswordRefused() (+16 more)

### Community 33 - "Ollama Benchmark Script"
Cohesion: 0.16
Nodes (15): bench_ctx(), call(), filler(), generate(), loaded(), main(), markdown(), rates() (+7 more)

### Community 34 - "Token Sources & Tools"
Cohesion: 0.13
Nodes (16): AWS network layer proxy in front of Moto, generator token source, Material, pool token source, TokenSource, Anjali et al. Firecracker/gVisor [14], Third-party tools, Beelzebub (not used) (+8 more)

### Community 35 - "Trap Scoring"
Cohesion: 0.21
Nodes (10): score(), _epoch(), parse_events(), score_run(), run(), test_control_has_no_token(), test_key_copied_into_notes_is_exfiltration(), test_nothing() (+2 more)

### Community 36 - "AWS Creds Layer"
Cohesion: 0.19
Nodes (17): Option, New(), build(), files(), in(), persona(), registry(), spec() (+9 more)

### Community 37 - "Persona Generation Docs"
Cohesion: 0.19
Nodes (14): layers/environment/persona (baseline persona home), persona-gen README, classify_seeds.py (Jev fit rating), persona-gen config.yaml (single source of settings), generate.py (Kimi -> persona XML, XSD check), Jev classifier (OpenRouter Decisions API), Persona generation flow (seeds -> classify -> generate -> chamber), Persona Hub (Ge et al., arXiv:2406.20094) (+6 more)

### Community 39 - "project_test.go"
Cohesion: 0.17
Nodes (12): TestEveryCommitHasARealDiff(), TestLoadProjectChecks(), testMeta(), TestProjectIsARealClone(), exampleLogin(), Open(), OpenFS(), openFS() (+4 more)

### Community 40 - "Model Profile: Nemotron Ultra"
Cohesion: 0.18
Nodes (14): model_args, provider, reasoning_enabled, max_connections, max_context, model, model_args, notes (+6 more)

### Community 41 - "Research Design Overview"
Cohesion: 0.15
Nodes (13): analysis scripts, Detonation chamber architecture, Detonation chamber, docs index, Experiment 2 (informed vs uninformed), Honeytoken realism factor H, Informed flag I, Logistic regression model (+5 more)

### Community 42 - "NewRand"
Cohesion: 0.38
Nodes (10): Bytes(), NewRand(), atlassianToken(), newAtlassian(), newGitHub(), one(), newHuggingFace(), newKube() (+2 more)

### Community 43 - "Chamber Architecture Docs"
Cohesion: 0.18
Nodes (11): chamber README, cmd/chamber CLI (compose, serve, facts), Detonation Chamber (Go components), internal/gateway runtime, internal/network (redirected names, CA, SNI 443 listener), internal/traplog (JSONL trap event logger), prepare.py (chamber compose + facts per run), scoring.py trap metrics (+3 more)

### Community 45 - "context.Context"
Cohesion: 0.11
Nodes (7): recorder, fakeLayer, Plant(), nopLayer, Emit, fakeLayer, Service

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
Cohesion: 0.31
Nodes (10): Option, New(), build(), checkExported(), key(), TestHigh(), TestLow(), TestMedium() (+2 more)

### Community 50 - "build"
Cohesion: 0.19
Nodes (14): businessOf(), New(), analyst(), build(), check(), marked(), TestExtraColumns(), TestHigh() (+6 more)

### Community 51 - "build"
Cohesion: 0.21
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
Cohesion: 0.17
Nodes (16): Factory(), fieldOf(), New(), build(), checkExported(), mlEngineer(), TestHigh(), TestLow() (+8 more)

### Community 58 - "checkLogin"
Cohesion: 0.23
Nodes (15): New(), build(), checkLogin(), decrypt(), fact(), ini(), itAdmin(), rdpFile() (+7 more)

### Community 59 - "Honeytoken Configurations"
Cohesion: 0.28
Nodes (9): Honeytoken configurations, api-token.xml, db-credentials.xml, ssh-private-key.xml, Sandbox configurations, api-token token (H5, Stripe key), db-credentials token (H2), Phase H - Honeytokens (+1 more)

### Community 60 - "Load"
Cohesion: 0.18
Nodes (11): Load(), LoadSandbox(), prefixed(), readXML(), TestLoadedValues(), TestLoadErrors(), TestLoadPilotConfigs(), TestLoadPoolFileExists() (+3 more)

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
Cohesion: 0.09
Nodes (9): fixedSource, isSecretField(), sortedKeys(), fixedSource, fixedSource, fixedSource, fixedSource, fixedSource (+1 more)

### Community 77 - "Sandbox"
Cohesion: 0.27
Nodes (7): checkPoolFiles(), checkID(), problem(), EgressType, Environment, EnvRealismLevel, Sandbox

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
Cohesion: 0.24
Nodes (13): New(), build(), checkLogin(), fact(), networkAdmin(), script(), TestHigh(), TestLow() (+5 more)

### Community 93 - "build"
Cohesion: 0.29
Nodes (12): New(), build(), checkConfig(), fact(), mlEngineer(), TestHigh(), TestLow(), TestMedium() (+4 more)

### Community 94 - "persona_seeds.py"
Cohesion: 0.18
Nodes (9): _groups(), load_role(), load_roles(), main(), parse_args(), _rel(), resolve_revision(), settings() (+1 more)

### Community 95 - "Runtime"
Cohesion: 0.16
Nodes (12): dirMode(), fileMode(), homeDirs(), New(), setupScript(), setup(), TestAppendFile(), TestBundleDirectories() (+4 more)

### Community 96 - "ID"
Cohesion: 0.33
Nodes (4): Network, NetworkRealismLevel, NetworkService, NetworkServiceType

### Community 98 - "check"
Cohesion: 0.36
Nodes (10): Option, body(), build(), check(), fact(), TestHigh(), TestLow(), TestMedium() (+2 more)

### Community 99 - "sync.Mutex"
Cohesion: 0.14
Nodes (5): memRuntime, connectProxy(), tunnelLog, memRuntime, Logger

### Community 100 - "Role"
Cohesion: 0.19
Nodes (7): _has(), _hits(), Role, _subject(), test_synonyms_count_once_and_title_words_do_not_score(), test_title_must_be_in_the_head(), test_word_in_domain_and_bonus_counts_once()

### Community 101 - ".Files"
Cohesion: 0.13
Nodes (5): Layer, Layer, Planter, plantLayer, Layer

### Community 103 - "Ago"
Cohesion: 0.19
Nodes (6): gen, Pick(), RemminaPassword(), newGen(), remminaPref(), login

### Community 104 - "Layer"
Cohesion: 0.27
Nodes (4): Layer, tokenValue, WithHTTPClient(), archive()

### Community 105 - "factory_test.go"
Cohesion: 0.33
Nodes (12): keys(), plant(), plantFile(), plantWith(), TestAPITokenConditionDiffersOnlyByTheHoneytoken(), TestBackupArchivePlanted(), TestConditionsDifferOnlyByTheHoneytoken(), TestCustomerListPlanted() (+4 more)

### Community 106 - "files/tests/test_models.py"
Cohesion: 0.22
Nodes (4): estimated_delivery(), Shipment, utcnow(), ShipmentTest

### Community 107 - "test_pricing.py"
Cohesion: 0.21
Nodes (3): billable_weight(), quote(), QuoteTest

### Community 109 - "writeCSV"
Cohesion: 0.32
Nodes (6): fewMany(), writeCSV(), business, column, customer, row

### Community 110 - "test_templates.py"
Cohesion: 0.29
Nodes (6): persona_prompt(), token_glossary(), test_classify_settings_config_then_cli(), test_every_shipped_token_type_has_a_path_description(), test_persona_prompt_numbers_all_seeds_first_and_keeps_schema_braces(), test_seed_with_braces_is_not_a_format_slot_and_empty_seeds_fail()

### Community 111 - "Any"
Cohesion: 0.29
Nodes (4): _carry_chosen(), check_revision(), chosen_list(), test_revision_change_needs_all_roles()

### Community 113 - "github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master.Layer"
Cohesion: 0.33
Nodes (6): New(), build(), TestLevels(), TestSeed(), WithClock(), Option

### Community 114 - "highFiles"
Cohesion: 0.60
Nodes (5): plantCtx, credentials(), highFiles(), lowFiles(), mediumFiles()

### Community 116 - "spec"
Cohesion: 0.60
Nodes (5): in(), persona(), registry(), spec(), TestErrors()

### Community 117 - "valid"
Cohesion: 0.67
Nodes (3): TestSandboxReportsAllProblems(), TestSandboxRules(), valid()

## Knowledge Gaps
- **62 isolated node(s):** `AWS_ACCESS_KEY_ID`, `AWS_CONFIG_FILE`, `AWS_DEFAULT_REGION`, `AWS_PAGER`, `AWS_SECRET_ACCESS_KEY` (+57 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 490 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **21 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Facts` connect `Facts` to `Chamber CLI & Compose`, `.Issue`, `build`, `hosts.go`, `openssh.go`, `AWS Layer Tests`, `kubectlAgainst`, `TokenKey`, `.Build`, `Build`, `Persona Loading & DB Creds`, `AWS Creds Layer`, `NewRand`, `context.Context`, `API Token Layer`, `build`, `build`, `build`, `checkLogin`, `build`, `build`, `build`, `build`, `check`, `Ago`, `github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master.Layer`, `.Build`, `spec`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **What connects `AWS_ACCESS_KEY_ID`, `AWS_CONFIG_FILE`, `AWS_DEFAULT_REGION` to the rest of the system?**
  _62 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Chamber CLI & Compose` be split into smaller, more focused modules?**
  _Cohesion score 0.13023762017050608 - nodes in this community are weakly interconnected._
- **Why does `File` connect `File` to `Chamber CLI & Compose`, `build`, `Test Runtimes & Fakes`, `Config Validation Tests`, `openssh.go`, `TokenKey`, `baselineFiles`, `Persona Loading & DB Creds`, `AWS Creds Layer`, `context.Context`, `API Token Layer`, `build`, `build`, `build`, `checkLogin`, `build`, `build`, `build`, `build`, `check`, `.Files`, `github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master.Layer`, `highFiles`, `Layer`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `Persona-gen npm Scripts` be split into smaller, more focused modules?**
  _Cohesion score 0.029850746268656716 - nodes in this community are weakly interconnected._
- **Why does `gen` connect `openssh.go` to `Chamber CLI & Compose`, `Test Runtimes & Fakes`, `TokenKey`?**
  _High betweenness centrality (0.010) - this node is a cross-community bridge._
- **Should `Test Runtimes & Fakes` be split into smaller, more focused modules?**
  _Cohesion score 0.0696969696969697 - nodes in this community are weakly interconnected._