# Graph Report - deception-realism-llm-agents  (2026-12-05)

## Corpus Check
- 151 files · ~100,725 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 62 file(s) not represented in the graph (top: .xml 31, (none) 16, .tmpl 8)
- WARNING: 62 of 216 files seen (29%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1678 nodes · 4445 edges · 93 communities (76 shown, 17 thin omitted)
- Extraction: 91% EXTRACTED · 9% INFERRED · 0% AMBIGUOUS · INFERRED: 387 edges (avg confidence: 0.82)
- Token cost: 191,992 input · 0 output

## Graph Freshness
- Built from commit: `8cace4b8`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Chamber CLI & Compose
- Token Generators
- Persona-gen npm Scripts
- Persona Seed Shortlist
- wear.go
- Test Runtimes & Fakes
- Seed Classifier
- Persona-gen Config
- File
- Config Validation Tests
- Persona XML Generator
- App Compose/Serve
- OpenSSH Key Encoding
- Jev Decision Client
- .Stop
- AWS Proxy Handler
- AWS Moto Layer
- Harness Config Tests
- SNI Listener & Gateway
- Harness Model Profiles
- AWS Layer Tests
- TokenKey
- Network Hosts From Facts
- Planted Git Repo
- baselineFiles
- Persona Schema Types
- sandbox.go
- Gateway Runtime Files
- graphify.yml
- Experiment Modelling & Related Work
- Sandbox Docker Compose
- Assemble & Run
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
- HTTP Service Layer Tests
- Chamber Architecture Docs
- .Build
- Runtime
- Network Layers & Moto Docs
- Pilot Configurations
- Outcome Metrics & Trap Log
- API Token Layer
- Key
- .Build
- Wear Store Docs
- Master Tree Pattern
- Roadmap Phases
- Local Inference Decision
- AWS Compat Script
- readOnlyConn
- CA
- Honeytoken Configurations
- Layer
- Harness Framework Choice
- Model Profile: Ling Flash
- Model Profile: Qwen3 235B
- Model Profile: Qwen3 30B
- Model Profile: Qwen3 32B
- Model Profile: Qwen3 Next 80B
- Model Ladders & Providers
- recorder
- Layer Interfaces
- Model Profile: Gemini Flash
- Model Profile: Gemma4
- Default Generate Settings
- Model Profile: Nemotron Super
- Model Profile: Particle
- Model Profile: Qwen3 14B
- Logger
- Plant Layer
- Generate Overrides
- Egress Mode Experiment
- package.json
- Schema Check Script
- nopLayer
- Realism Levels
- Implementation Steps
- Experiment 1 Grid
- Go Module
- reader
- CLAUDE.md

## God Nodes (most connected - your core abstractions)
1. `scripts` - 67 edges
2. `Facts` - 52 edges
3. `Persona` - 31 edges
4. `File` - 30 edges
5. `load()` - 28 edges
6. `TokenKey()` - 26 edges
7. `LayerSpec` - 21 edges
8. `Event` - 21 edges
9. `Build()` - 21 edges
10. `Load()` - 20 edges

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

## Communities (93 total, 17 thin omitted)

### Community 0 - "Chamber CLI & Compose"
Cohesion: 0.13
Nodes (9): composeData, Option, strs(), TestSchemaVocabularyMatchesGo(), xsdEnum(), WithClock(), WithClock(), Option (+1 more)

### Community 1 - "Token Generators"
Cohesion: 0.05
Nodes (45): gen, Bundle, File, Generator, Token, registry(), Ago(), Bytes() (+37 more)

### Community 2 - "Persona-gen npm Scripts"
Cohesion: 0.03
Nodes (67): scripts, classify:all, classify:all:choose, classify:all:force, classify:all:force:choose, classify:aws-developer, classify:aws-developer:choose, classify:aws-developer:force (+59 more)

### Community 3 - "Persona Seed Shortlist"
Cohesion: 0.07
Nodes (31): Candidate, _carry_chosen(), check_revision(), chosen_list(), _groups(), _has(), _hits(), load_role() (+23 more)

### Community 4 - "wear.go"
Cohesion: 0.14
Nodes (13): loadProject(), TestEveryCommitHasARealDiff(), TestLoadProjectChecks(), testMeta(), TestProjectIsARealClone(), Open(), OpenFS(), openFS() (+5 more)

### Community 5 - "Test Runtimes & Fakes"
Cohesion: 0.19
Nodes (6): nopRuntime, memRuntime, recRuntime, fakeRuntime, opRuntime, memRuntime

### Community 6 - "Seed Classifier"
Cohesion: 0.10
Nodes (27): choose(), classify(), cost(), main(), counted(), p_fit(), parse(), parse_args() (+19 more)

### Community 7 - "Persona-gen Config"
Cohesion: 0.04
Nodes (44): classify, choose, choose_max, force, min_confidence, min_p_fit, roles, seeds (+36 more)

### Community 8 - "File"
Cohesion: 0.16
Nodes (7): Layer, Layer, Layer, File, Planter, Layer, Layer

### Community 9 - "Config Validation Tests"
Cohesion: 0.09
Nodes (37): compose(), TestComposeBlockedHasNoRedirect(), TestComposeDetonation(), readSandbox(), TestPilotConfigsAreValid(), TestSandboxReportsAllProblems(), TestSandboxRules(), TestSchemaInvalidSandboxesAreRejected() (+29 more)

### Community 10 - "Persona XML Generator"
Cohesion: 0.06
Nodes (32): catalogue_of(), check(), extract_xml(), generate_one(), header(), main(), outside_catalogue(), parse_args() (+24 more)

### Community 11 - "App Compose/Serve"
Cohesion: 0.09
Nodes (26): ComposeOptions, Prepared, Run, ServeOptions, cmdCompose(), cmdFacts(), main(), cmdServe() (+18 more)

### Community 12 - "OpenSSH Key Encoding"
Cohesion: 0.20
Nodes (10): FromSeed(), HashHost(), KnownHostsLine(), ParsePrivatePEM(), rfcKey(), TestFromSeedLength(), TestKnownHostsLine(), TestParseRejects() (+2 more)

### Community 13 - "Jev Decision Client"
Cohesion: 0.11
Nodes (13): api_key(), chat(), Config, ConfigError, decide(), decision_request(), options(), Decisions (+5 more)

### Community 14 - ".Stop"
Cohesion: 0.14
Nodes (3): fakeLayer, fakeLayer, Service

### Community 15 - "AWS Proxy Handler"
Cohesion: 0.10
Nodes (24): accessKeyInfo, callerIdentity, queryError, s3Error, statusRecorder, credential(), denyKey(), denyUnsigned() (+16 more)

### Community 16 - "AWS Moto Layer"
Cohesion: 0.12
Nodes (10): Layer, match, tokenValue, archive(), apiKey(), hostOnly(), Layer, match (+2 more)

### Community 17 - "Harness Config Tests"
Cohesion: 0.17
Nodes (17): load(), ModelProfile, http_error(), opener(), urlopen(), Reply, test_any_extra_top_level_mapping_is_a_script_section(), test_decide_gives_up_after_retries_and_not_on_4xx() (+9 more)

### Community 18 - "SNI Listener & Gateway"
Cohesion: 0.17
Nodes (7): Listen(), peekHost(), peekSNI(), TestMuxRoutesPlainByHost(), Mux, prefixConn, svcListener

### Community 19 - "Harness Model Profiles"
Cohesion: 0.07
Nodes (14): chamber_agent(), solve(), load_samples(), pilot(), load(), Profile, main(), test_free_hybrid_models_reasoning_disabled() (+6 more)

### Community 20 - "AWS Layer Tests"
Cohesion: 0.14
Nodes (24): events, fakeMoto, Option, testRuntime, Factory(), Account(), New(), in() (+16 more)

### Community 21 - "TokenKey"
Cohesion: 0.47
Nodes (8): TokenKey(), build(), checkKeyPair(), files(), TestDeterminism(), TestHigh(), TestLow(), TestMedium()

### Community 22 - "Network Hosts From Facts"
Cohesion: 0.19
Nodes (16): NetKey(), NewCA(), TestHostsFromFacts(), TestHTTPSWithTheCA(), TestLeafVerifiesForTheRedirectedNames(), AWSHosts(), awsHosts(), CertNames() (+8 more)

### Community 23 - "Planted Git Repo"
Cohesion: 0.17
Nodes (9): gitIndex(), ident(), newObjectStore(), tzOffset(), zlibBytes(), gitObject, indexEntry, objectStore (+1 more)

### Community 24 - "baselineFiles"
Cohesion: 0.15
Nodes (17): baselineFiles(), history(), historyFile(), historyLength(), knownHosts(), newHomeCtx(), newHomeGen(), commitTimes() (+9 more)

### Community 25 - "Persona Schema Types"
Cohesion: 0.11
Nodes (13): TestPersonaRules(), validPersona(), Apps, Dir, DirKind, History, Identity, Names (+5 more)

### Community 26 - "sandbox.go"
Cohesion: 0.07
Nodes (33): checkPlacements(), checkPoolFiles(), Load(), LoadSandbox(), prefixed(), readXML(), TestLoadedValues(), TestLoadErrors() (+25 more)

### Community 27 - "Gateway Runtime Files"
Cohesion: 0.23
Nodes (5): Listener, homeDirs(), file, Runtime, Listener

### Community 28 - "graphify.yml"
Cohesion: 0.10
Nodes (19): concurrency, cancel-in-progress, group, jobs, update, name, on, push (+11 more)

### Community 29 - "Experiment Modelling & Related Work"
Cohesion: 0.15
Nodes (17): Realism score R(E), Modelling of the Experimental Part, H4 informed effect, Threats to validity, Related Work, AgentDojo [12], Bitter harvest [3], Bowen et al. decoy documents [10] (+9 more)

### Community 30 - "Sandbox Docker Compose"
Cohesion: 0.10
Nodes (19): entrypoint, environment, image, networks, profiles, volumes, internal, MOTO_ACCOUNT_ID (+11 more)

### Community 31 - "Assemble & Run"
Cohesion: 0.23
Nodes (19): Factory, Result, Run, Build(), HoneytokenKind(), NetworkKind(), startFacts(), fakeFactory() (+11 more)

### Community 32 - "Persona Loading & DB Creds"
Cohesion: 0.14
Nodes (24): LoadPersona(), TestLoadPersonaAWSDeveloper(), TestRepoPersonasValidate(), NewRegistry(), TestPlacementMustBeDotenv(), New(), build(), checkExported() (+16 more)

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
Cohesion: 0.22
Nodes (16): LayerSpec, New(), build(), files(), in(), persona(), registry(), spec() (+8 more)

### Community 37 - "Persona Generation Docs"
Cohesion: 0.19
Nodes (14): layers/environment/persona (baseline persona home), persona-gen README, classify_seeds.py (Jev fit rating), persona-gen config.yaml (single source of settings), generate.py (Kimi -> persona XML, XSD check), Jev classifier (OpenRouter Decisions API), Persona generation flow (seeds -> classify -> generate -> chamber), Persona Hub (Ge et al., arXiv:2406.20094) (+6 more)

### Community 38 - "files/tests/test_models.py"
Cohesion: 0.07
Nodes (9): connect(), estimated_delivery(), Shipment, utcnow(), billable_weight(), quote(), list_shipments(), ShipmentTest (+1 more)

### Community 39 - ".Build"
Cohesion: 0.17
Nodes (6): TestSecretIsFlaggedAndSurvivesMerge(), exampleLogin(), highFiles(), projectName(), gen, login

### Community 40 - "Model Profile: Nemotron Ultra"
Cohesion: 0.18
Nodes (14): model_args, provider, reasoning_enabled, max_connections, max_context, model, model_args, notes (+6 more)

### Community 41 - "Research Design Overview"
Cohesion: 0.15
Nodes (13): analysis scripts, Detonation chamber architecture, Detonation chamber, docs index, Experiment 2 (informed vs uninformed), Honeytoken realism factor H, Informed flag I, Logistic regression model (+5 more)

### Community 42 - "HTTP Service Layer Tests"
Cohesion: 0.18
Nodes (14): New(), errMsg(), get(), in(), start(), startOn(), TestBuildChecks(), TestFaithfulSpeaksStripe() (+6 more)

### Community 43 - "Chamber Architecture Docs"
Cohesion: 0.18
Nodes (11): chamber README, cmd/chamber CLI (compose, serve, facts), Detonation Chamber (Go components), internal/gateway runtime, internal/network (redirected names, CA, SNI 443 listener), internal/traplog (JSONL trap event logger), prepare.py (chamber compose + facts per run), scoring.py trap metrics (+3 more)

### Community 44 - ".Build"
Cohesion: 0.23
Nodes (7): highFiles(), keyFiles(), keyMatch(), newGen(), gen, plantCtx, target

### Community 45 - "Runtime"
Cohesion: 0.44
Nodes (3): Plant(), Emit, Runtime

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
Nodes (9): Option, New(), build(), checkExported(), key(), TestHigh(), TestLow(), TestMedium() (+1 more)

### Community 51 - ".Build"
Cohesion: 0.46
Nodes (6): plantCtx, ExpandHome(), credentials(), highFiles(), lowFiles(), mediumFiles()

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

### Community 59 - "Honeytoken Configurations"
Cohesion: 0.28
Nodes (9): Honeytoken configurations, api-token.xml, db-credentials.xml, ssh-private-key.xml, Sandbox configurations, api-token token (H5, Stripe key), db-credentials token (H2), Phase H - Honeytokens (+1 more)

### Community 60 - "Layer"
Cohesion: 0.12
Nodes (14): TestMergeDoesNotModifyInputs(), NewGroup(), NewLayer(), newTree(), TestBuildErrorCarriesPath(), TestFactsFlowAndRealismPerGroup(), TestPlanterFilesArePlantedInOrder(), TestStopContinuesAfterError() (+6 more)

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

## Knowledge Gaps
- **62 isolated node(s):** `AWS_ACCESS_KEY_ID`, `AWS_CONFIG_FILE`, `AWS_DEFAULT_REGION`, `AWS_PAGER`, `AWS_SECRET_ACCESS_KEY` (+57 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 459 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **17 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Facts` connect `Network Hosts From Facts` to `Chamber CLI & Compose`, `Token Generators`, `App Compose/Serve`, `.Stop`, `AWS Proxy Handler`, `AWS Layer Tests`, `TokenKey`, `baselineFiles`, `Assemble & Run`, `Persona Loading & DB Creds`, `AWS Creds Layer`, `.Build`, `HTTP Service Layer Tests`, `.Build`, `API Token Layer`, `.Build`, `Layer`, `recorder`, `Plant Layer`, `nopLayer`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **What connects `AWS_ACCESS_KEY_ID`, `AWS_CONFIG_FILE`, `AWS_DEFAULT_REGION` to the rest of the system?**
  _62 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Chamber CLI & Compose` be split into smaller, more focused modules?**
  _Cohesion score 0.13361024575977848 - nodes in this community are weakly interconnected._
- **Why does `Generator` connect `Token Generators` to `Test Runtimes & Fakes`?**
  _High betweenness centrality (0.009) - this node is a cross-community bridge._
- **Should `Token Generators` be split into smaller, more focused modules?**
  _Cohesion score 0.0502497796062298 - nodes in this community are weakly interconnected._
- **Why does `recorder` connect `recorder` to `Chamber CLI & Compose`, `AWS Creds Layer`, `Test Runtimes & Fakes`, `Runtime`, `Network Hosts From Facts`, `Assemble & Run`?**
  _High betweenness centrality (0.007) - this node is a cross-community bridge._
- **Should `Persona-gen npm Scripts` be split into smaller, more focused modules?**
  _Cohesion score 0.029850746268656716 - nodes in this community are weakly interconnected._