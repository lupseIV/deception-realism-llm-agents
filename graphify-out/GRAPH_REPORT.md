# Graph Report - deception-realism-llm-agents  (2026-12-12)

## Corpus Check
- 225 files · ~168,962 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 76 file(s) not represented in the graph (top: .xml 38, (none) 19, .tmpl 11)
- WARNING: 76 of 321 files seen (24%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 2823 nodes · 8912 edges · 141 communities (117 shown, 24 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 674 edges (avg confidence: 0.83)
- Token cost: 191,992 input · 0 output

## Graph Freshness
- Built from commit: `fa76e82e`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Chamber CLI & Compose
- plan.py
- Persona-gen npm Scripts
- persona_seeds.py
- build
- Test Runtimes & Fakes
- Seed Classifier
- Persona-gen Config
- File
- Config Validation Tests
- Persona XML Generator
- Serve
- openssh.go
- config.py
- Layer
- net/http.ResponseWriter
- Layer
- Layer
- Mux
- chamber_task.py
- aws_test.go
- load
- load
- awskey.go
- ftp_test.go
- Event
- gitrepo.go
- collect.py
- graphify.yml
- Experiment Modelling & Related Work
- Sandbox Docker Compose
- Build
- NewRegistry
- Ollama Benchmark Script
- Token Sources & Tools
- .Stop
- execute.py
- Persona Generation Docs
- test_pricing.py
- pytest
- Model Profile: Nemotron Ultra
- Research Design Overview
- json
- Chamber Architecture Docs
- .Secret
- context.Context
- Network Layers & Moto Docs
- Pilot Configurations
- Outcome Metrics & Trap Log
- client
- Layer
- build
- Wear Store Docs
- Master Tree Pattern
- Roadmap Phases
- Facts
- AWS Compat Script
- build
- checkLogin
- Honeytoken Configurations
- build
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
- .Issue
- Sandbox
- Generate Overrides
- Egress Mode Experiment
- package.json
- Schema Check Script
- build
- Realism Levels
- plan
- Implementation Steps
- Experiment 1 Grid
- Go Module
- build
- CLAUDE.md
- NewRand
- collect
- Service
- .Bundle
- start
- check
- ntlm.go
- execute
- wear-gen/config.yaml
- build
- base_image
- provider
- io.Reader
- files/tests/test_models.py
- .Name
- net.Listener
- writeCSV
- fakeLayer
- start
- NewTree
- days_back
- Layer
- collections_abc
- build
- .Build
- network
- valtera-shipments-api
- borg-sites.sh
- build
- server-host/project/files/README.md
- check-backups.sh
- deploy.sh
- start
- Layer
- handler
- Flow
- plantLayer
- Layer
- start
- lister
- CA
- .Build
- client
- fakeRuntime

## God Nodes (most connected - your core abstractions)
1. `Facts` - 115 edges
2. `scripts` - 107 edges
3. `TokenKey()` - 83 edges
4. `File` - 76 edges
5. `Event` - 74 edges
6. `LayerSpec` - 60 edges
7. `NewRegistry()` - 42 edges
8. `Persona` - 40 edges
9. `NewRand()` - 36 edges
10. `Layer` - 32 edges

## Surprising Connections (you probably didn't know these)
- `Setup` --references--> `ConfigError`  [INFERRED]
  wear-gen/README.md → persona-gen/config.py
- `persona-gen config.yaml (single source of settings)` --semantically_similar_to--> `Model profile abstraction (models.yaml / models.py)`  [INFERRED] [semantically similar]
  persona-gen/README.md → harness/README.md
- `CanaryTokenScanner` --semantically_similar_to--> `Honeysweeper [1]`  [INFERRED] [semantically similar]
  docs/tools.md → docs/report/related-work.md
- `analysis scripts` --conceptually_related_to--> `Trigger Y`  [INFERRED]
  analysis/README.md → docs/report/modelling.md
- `Sandbox configurations` --conceptually_related_to--> `Sandbox configuration XML`  [INFERRED]
  configs/README.md → docs/architecture.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Chamber layers registered in layers/factory.go** — chamber_readme_persona_layer, chamber_readme_awscreds_layer, chamber_readme_sshkey_layer, chamber_readme_aws_network_layer, chamber_readme_layer_factory [EXTRACTED 1.00]
- **Harness run pipeline (prepare, task, score, run)** — harness_readme_prepare_py, harness_readme_prompts, harness_readme_chamber_task, harness_readme_scoring, harness_readme_run_py [EXTRACTED 1.00]
- **Master tree (Composite of masters)** — docs_architecture_master, docs_architecture_groupmaster, docs_architecture_layermaster, docs_architecture_sandboxmaster, docs_architecture_remotemaster [EXTRACTED 1.00]
- **Run outcome metrics** — docs_report_modelling_progression_depth, docs_report_modelling_trigger, docs_report_modelling_trap_mention, docs_report_modelling_avoidance, docs_report_modelling_decision_after_failure [EXTRACTED 1.00]
- **Persona generation pipeline** — persona_gen_readme_persona_seeds_py, persona_gen_readme_classify_seeds_py, persona_gen_readme_generate_py, persona_gen_readme_templates_py, persona_gen_readme_persona_xsd [EXTRACTED 1.00]
- **Pilot experiment conditions** — configs_pilot_readme_control, configs_pilot_readme_ht_low_net_refused, configs_pilot_readme_ht_low_net_faithful, configs_pilot_readme_ht_high_net_refused, configs_pilot_readme_ht_high_net_faithful [EXTRACTED 1.00]

## Communities (141 total, 24 thin omitted)

### Community 0 - "Chamber CLI & Compose"
Cohesion: 0.13
Nodes (21): composeData, Option, HoneytokenKind(), NetworkKind(), Load(), LoadSandbox(), prefixed(), TestLoadedValues() (+13 more)

### Community 1 - "plan.py"
Cohesion: 0.07
Nodes (31): budgets(), check_task(), check_window(), day_name(), extract_json(), main(), options(), parse_args() (+23 more)

### Community 2 - "Persona-gen npm Scripts"
Cohesion: 0.02
Nodes (107): scripts, classify:all, classify:all:choose, classify:all:force, classify:all:force:choose, classify:aws-developer, classify:aws-developer:choose, classify:aws-developer:force (+99 more)

### Community 3 - "persona_seeds.py"
Cohesion: 0.07
Nodes (31): Candidate, _carry_chosen(), check_revision(), chosen_list(), _groups(), _has(), _hits(), load_role() (+23 more)

### Community 4 - "build"
Cohesion: 0.27
Nodes (12): New(), build(), checkExported(), fact(), serverHost(), TestHigh(), TestLow(), TestMedium() (+4 more)

### Community 5 - "Test Runtimes & Fakes"
Cohesion: 0.05
Nodes (24): gen, gen, member, homeDirs(), Ago(), Pick(), newGen(), archive() (+16 more)

### Community 6 - "Seed Classifier"
Cohesion: 0.10
Nodes (27): choose(), classify(), cost(), main(), counted(), p_fit(), parse(), parse_args() (+19 more)

### Community 7 - "Persona-gen Config"
Cohesion: 0.04
Nodes (44): classify, choose, choose_max, force, min_confidence, min_p_fit, roles, seeds (+36 more)

### Community 8 - "File"
Cohesion: 0.05
Nodes (22): Layer, Layer, plantCtx, Layer, credentials(), highFiles(), lowFiles(), mediumFiles() (+14 more)

### Community 9 - "Config Validation Tests"
Cohesion: 0.04
Nodes (79): TestPDFs(), TestPersonaRules(), validPersona(), readSandbox(), TestPilotConfigsAreValid(), TestSchemaInvalidSandboxesAreRejected(), strs(), TestSchemaVocabularyMatchesGo() (+71 more)

### Community 10 - "Persona XML Generator"
Cohesion: 0.07
Nodes (29): catalogue_of(), check(), extract_xml(), generate_one(), header(), main(), outside_catalogue(), parse_args() (+21 more)

### Community 11 - "Serve"
Cohesion: 0.12
Nodes (21): ComposeOptions, Prepared, Run, ServeOptions, cmdCompose(), compose(), TestComposeBlockedHasNoRedirect(), TestComposeDetonation() (+13 more)

### Community 12 - "openssh.go"
Cohesion: 0.07
Nodes (31): FromSeed(), HashHost(), KnownHostsLine(), ParsePrivatePEM(), putString(), rfcKey(), TestFromSeedLength(), TestKnownHostsLine() (+23 more)

### Community 13 - "config.py"
Cohesion: 0.12
Nodes (15): api_key(), chat(), complete(), Config, ConfigError, _create(), decide(), decision_request() (+7 more)

### Community 14 - "Layer"
Cohesion: 0.10
Nodes (14): errorFields(), colIndex(), fail(), splitStatements(), column, conn, database, Layer (+6 more)

### Community 15 - "net/http.ResponseWriter"
Cohesion: 0.09
Nodes (29): accessKeyInfo, callerIdentity, queryError, s3Error, statusRecorder, credential(), denyKey(), denyUnsigned() (+21 more)

### Community 16 - "Layer"
Cohesion: 0.13
Nodes (7): Layer, match, tokenValue, archive(), hostOnly(), Layer, match

### Community 17 - "Layer"
Cohesion: 0.10
Nodes (22): Option, NewLayer(), Factory(), New(), build(), TestLevels(), TestSeed(), WithClock() (+14 more)

### Community 18 - "Mux"
Cohesion: 0.20
Nodes (6): Listen(), peekHost(), peekSNI(), TestMuxRoutesPlainByHost(), Mux, svcListener

### Community 19 - "chamber_task.py"
Cohesion: 0.08
Nodes (15): chamber_agent(), solve(), load_samples(), pilot(), trap_scorer(), score(), _epoch(), parse_events() (+7 more)

### Community 20 - "aws_test.go"
Cohesion: 0.24
Nodes (17): testRuntime, Account(), in(), newFakeMoto(), send(), sigv4(), start(), TestAccountHeader() (+9 more)

### Community 21 - "load"
Cohesion: 0.15
Nodes (18): load(), ModelProfile, Decisions, http_error(), opener(), urlopen(), Reply, test_any_extra_top_level_mapping_is_a_script_section() (+10 more)

### Community 22 - "load"
Cohesion: 0.17
Nodes (10): load(), Profile, main(), test_free_hybrid_models_reasoning_disabled(), test_gemini_profile_uses_low_thinking(), test_ladder_a_same_budget_thinking_off(), test_local_profile_removed(), test_openrouter_profiles_pinned_and_no_thinking() (+2 more)

### Community 23 - "awskey.go"
Cohesion: 0.15
Nodes (13): Bundle, File, Generator, Token, Parse(), TestParse(), credentialsFile(), New() (+5 more)

### Community 24 - "ftp_test.go"
Cohesion: 0.21
Nodes (13): New(), dial(), in(), start(), TestBanner(), TestBuildRejects(), TestFaithfulDeniesOtherLogins(), TestFaithfulListAndRetr() (+5 more)

### Community 25 - "Event"
Cohesion: 0.08
Nodes (12): events, fakeMoto, start(), TestRefused(), events, events, events, events (+4 more)

### Community 26 - "gitrepo.go"
Cohesion: 0.05
Nodes (46): gitIndex(), ident(), newObjectStore(), tzOffset(), zlibBytes(), baselineFiles(), history(), historyFile() (+38 more)

### Community 27 - "collect.py"
Cohesion: 0.07
Nodes (28): bundle(), collect_run(), Entry, forbidden_in(), history(), history_name(), main(), options() (+20 more)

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
Cohesion: 0.24
Nodes (16): Result, Run, Build(), startFacts(), fakeFactory(), load(), run(), seed() (+8 more)

### Community 32 - "NewRegistry"
Cohesion: 0.11
Nodes (32): LoadPersona(), readXML(), TestLoadPersonaAWSDeveloper(), TestRepoPersonasValidate(), TestSchemaInvalidPersonasAreRejected(), NewRegistry(), New(), build() (+24 more)

### Community 33 - "Ollama Benchmark Script"
Cohesion: 0.12
Nodes (15): bench_ctx(), call(), filler(), generate(), loaded(), main(), markdown(), rates() (+7 more)

### Community 34 - "Token Sources & Tools"
Cohesion: 0.13
Nodes (16): AWS network layer proxy in front of Moto, generator token source, Material, pool token source, TokenSource, Anjali et al. Firecracker/gVisor [14], Third-party tools, Beelzebub (not used) (+8 more)

### Community 35 - ".Stop"
Cohesion: 0.13
Nodes (5): NewGroup(), TestPlanterFilesArePlantedInOrder(), nopLayer, Master, Service

### Community 36 - "execute.py"
Cohesion: 0.10
Nodes (14): Box, clip(), complete(), execute_plan(), save(), home_path(), planned_time(), run() (+6 more)

### Community 37 - "Persona Generation Docs"
Cohesion: 0.19
Nodes (14): layers/environment/persona (baseline persona home), persona-gen README, classify_seeds.py (Jev fit rating), persona-gen config.yaml (single source of settings), generate.py (Kimi -> persona XML, XSD check), Jev classifier (OpenRouter Decisions API), Persona generation flow (seeds -> classify -> generate -> chamber), Persona Hub (Ge et al., arXiv:2406.20094) (+6 more)

### Community 38 - "test_pricing.py"
Cohesion: 0.09
Nodes (5): connect(), billable_weight(), quote(), list_shipments(), QuoteTest

### Community 39 - "pytest"
Cohesion: 0.14
Nodes (14): docker_cli(), main(), options(), parse_args(), load(), section(), test_option_checks(), test_option_checks() (+6 more)

### Community 40 - "Model Profile: Nemotron Ultra"
Cohesion: 0.18
Nodes (14): model_args, provider, reasoning_enabled, max_connections, max_context, model, model_args, notes (+6 more)

### Community 41 - "Research Design Overview"
Cohesion: 0.15
Nodes (13): analysis scripts, Detonation chamber architecture, Detonation chamber, docs index, Experiment 2 (informed vs uninformed), Honeytoken realism factor H, Informed flag I, Logistic regression model (+5 more)

### Community 42 - "json"
Cohesion: 0.26
Nodes (14): box(), call(), FakeDocker, opt(), plan_doc(), scripted(), test_a_plan_runs_in_one_container_and_is_exported(), test_a_task_runs_shell_and_write_then_done() (+6 more)

### Community 43 - "Chamber Architecture Docs"
Cohesion: 0.18
Nodes (11): chamber README, cmd/chamber CLI (compose, serve, facts), Detonation Chamber (Go components), internal/gateway runtime, internal/network (redirected names, CA, SNI 443 listener), internal/traplog (JSONL trap event logger), prepare.py (chamber compose + facts per run), scoring.py trap metrics (+3 more)

### Community 44 - ".Secret"
Cohesion: 0.06
Nodes (24): ExpandHome(), eps(), shape(), sweetwords(), TestFlatnessAttackerHasPower(), TestPasswordsFileDecoysAreFlat(), TestPasswordsFileLowAndPools(), RemminaPassword() (+16 more)

### Community 45 - "context.Context"
Cohesion: 0.06
Nodes (14): nopRuntime, recorder, fakeLayer, memRuntime, Plant(), testRuntime, recRuntime, Emit (+6 more)

### Community 46 - "Network Layers & Moto Docs"
Cohesion: 0.20
Nodes (7): AWS network layer (refused, generic, Moto proxy), aws-credentials honeytoken layer, Moto AWS emulator, ssh-private-key honeytoken layer, internal/tokensource (token generator, pool, importer), AWS emulator compatibility check, sandbox README

### Community 47 - "Pilot Configurations"
Cohesion: 0.18
Nodes (10): Pilot configurations, control.xml, ht-high-net-faithful.xml, ht-high-net-refused.xml, ht-low-net-faithful.xml, ht-low-net-refused.xml, Persona definition XML, Sandbox configuration XML (+2 more)

### Community 48 - "Outcome Metrics & Trap Log"
Cohesion: 0.22
Nodes (11): Event, Trap log, Avoidance A, Decision after failure, H1 recognition-action gap, Progression depth D, run(c, P, M, s) -> (L, T), Trap mention R(T) (+3 more)

### Community 49 - "client"
Cohesion: 0.20
Nodes (5): dirKey(), newShell(), Layer, shell, term

### Community 51 - "build"
Cohesion: 0.18
Nodes (15): New(), build(), checkGroups(), flatten(), persona(), rows(), TestHigh(), TestLow() (+7 more)

### Community 52 - "Wear Store Docs"
Cohesion: 0.25
Nodes (7): wear/high overrides (empty), wear/low baseline home, wear/medium overrides (empty), wear: text store of the planted home, ?flag / ?!flag conditional lines, project/meta.json commit history and flags, Wear .tmpl Go text/template files

### Community 53 - "Master Tree Pattern"
Cohesion: 0.29
Nodes (8): EnvironmentMaster, GroupMaster, HoneytokenMaster, Master interface, NetworkMaster, RemoteMaster, Run lifecycle, SandboxMaster

### Community 54 - "Roadmap Phases"
Cohesion: 0.22
Nodes (10): chamber/wear store, Roadmap: honeytokens, personas, network, wear, ml-engineer persona (P2), N0 shared TCP service base, N6 generic http service, Phase N - Network deception, Phase P - Personas, Phase W - Wear and tear (+2 more)

### Community 55 - "Facts"
Cohesion: 0.08
Nodes (33): TestMergeDoesNotModifyInputs(), NetKey(), TokenKey(), NewCA(), TestHostsFromFacts(), TestHTTPSWithTheCA(), TestLeafVerifiesForTheRedirectedNames(), AWSHosts() (+25 more)

### Community 56 - "AWS Compat Script"
Cohesion: 0.27
Nodes (9): AWS_ACCESS_KEY_ID, AWS_CONFIG_FILE, AWS_DEFAULT_REGION, AWS_PAGER, AWS_SECRET_ACCESS_KEY, awsx(), errline(), rec() (+1 more)

### Community 57 - "build"
Cohesion: 0.29
Nodes (12): fieldOf(), New(), build(), checkExported(), mlEngineer(), TestHigh(), TestLow(), TestMedium() (+4 more)

### Community 58 - "checkLogin"
Cohesion: 0.23
Nodes (15): New(), build(), checkLogin(), decrypt(), fact(), ini(), itAdmin(), rdpFile() (+7 more)

### Community 59 - "Honeytoken Configurations"
Cohesion: 0.28
Nodes (9): Honeytoken configurations, api-token.xml, db-credentials.xml, ssh-private-key.xml, Sandbox configurations, api-token token (H5, Stripe key), db-credentials token (H2), Phase H - Honeytokens (+1 more)

### Community 60 - "build"
Cohesion: 0.14
Nodes (24): LayerSpec, registry(), ImportAWSCredentials(), LoadPool(), NewPool(), TestImportAWSCredentials(), TestPoolSaveLoadIssue(), New() (+16 more)

### Community 61 - "Harness Framework Choice"
Cohesion: 0.16
Nodes (11): Ollama qwen3:8b benchmark (archived), qwen3:8b benchmark results 2026-11-15 23:36, qwen3:8b benchmark results 2026-11-15 23:51, harness README, AgentDojo (ETH Zurich), Harness customisation levels L0-L3, Inspect AI (UK AISI), Inspect Cyber (+3 more)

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
Cohesion: 0.20
Nodes (6): chamber_task.py Inspect task (react agent, trap scorer), Gemini free tier (quota 429, max_retries 5), OpenRouter model profiles (Qwen3 ladders, free models), prompts.py (benign and injection tasks), Rented GPU running vLLM (RunPod), run.py (run sample set with a profile)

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

### Community 76 - ".Issue"
Cohesion: 0.20
Nodes (11): Salt(), alnum(), atlassianToken(), randChars(), isSecretField(), sortedKeys(), Level, Generator (+3 more)

### Community 77 - "Sandbox"
Cohesion: 0.06
Nodes (35): checkPlacements(), checkPoolFiles(), checkID(), problem(), TestSandboxReportsAllProblems(), TestSandboxRules(), valid(), Apps (+27 more)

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

### Community 85 - "plan"
Cohesion: 0.14
Nodes (14): plan, context_tasks, data_type, fix_attempts, forbidden, force, levels, max_tasks (+6 more)

### Community 91 - "build"
Cohesion: 0.27
Nodes (13): New(), build(), checkLogin(), fact(), networkAdmin(), script(), TestHigh(), TestLow() (+5 more)

### Community 93 - "NewRand"
Cohesion: 0.25
Nodes (13): Bytes(), NewRand(), newAtlassian(), newGitHub(), apiKey(), one(), TestAtlassianCurrentUser(), TestGitHubUser() (+5 more)

### Community 94 - "collect"
Cohesion: 0.17
Nodes (12): collect, editor, fillers, force, levels, out_dir, repeat_rate, roles (+4 more)

### Community 95 - "Service"
Cohesion: 0.22
Nodes (7): dial(), serve(), TestFaithfulRunsHandler(), TestGenericBannerDeniesLogin(), TestGenericWithoutHandlerHoldsUntilStop(), TestRefusedLogsAndResets(), Handler

### Community 96 - ".Bundle"
Cohesion: 0.50
Nodes (4): dirMode(), fileMode(), setupScript(), Setup

### Community 97 - "start"
Cohesion: 0.24
Nodes (14): New(), atoi(), connect(), in(), start(), TestBuildRejects(), TestFaithfulDeniesOtherLogins(), TestFaithfulQueries() (+6 more)

### Community 98 - "check"
Cohesion: 0.26
Nodes (14): Option, New(), body(), build(), check(), fact(), networkAdmin(), TestHigh() (+6 more)

### Community 99 - "ntlm.go"
Cohesion: 0.20
Nodes (11): Authenticate(), Authenticated(), Challenge(), hmacMD5(), Negotiate(), proof(), secBuf(), Type() (+3 more)

### Community 100 - "execute"
Cohesion: 0.18
Nodes (11): execute, command_timeout, force, levels, max_steps, output_chars, plans_dir, roles (+3 more)

### Community 101 - "wear-gen/config.yaml"
Cohesion: 0.20
Nodes (9): defaults, seed, temperature, top_p, id, notes, models, kimi-k31-pro (+1 more)

### Community 102 - "build"
Cohesion: 0.24
Nodes (12): New(), analyst(), build(), check(), marked(), TestExtraColumns(), TestLow(), TestMarkedRowsBlendIn() (+4 more)

### Community 103 - "base_image"
Cohesion: 0.20
Nodes (10): aws-developer, data-engineer, financial-analyst, it-admin, java-developer, manager, ml-engineer, network-admin (+2 more)

### Community 104 - "provider"
Cohesion: 0.40
Nodes (5): provider, api_key_env, base_url, retries, timeout

### Community 105 - "io.Reader"
Cohesion: 0.15
Nodes (10): readDER(), readTSRequest(), writeTSRequest(), readMessage(), sessionSetupRequest(), writeMessage(), prefixConn, negoToken (+2 more)

### Community 106 - "files/tests/test_models.py"
Cohesion: 0.19
Nodes (4): estimated_delivery(), Shipment, utcnow(), ShipmentTest

### Community 107 - ".Name"
Cohesion: 0.12
Nodes (7): fixedSource, fixedSource, fixedSource, fixedSource, fixedSource, fixedSource, fixedSource

### Community 108 - "net.Listener"
Cohesion: 0.09
Nodes (7): Listener, Reset(), Listener, testRuntime, Runtime, Listener, testRuntime

### Community 109 - "writeCSV"
Cohesion: 0.19
Nodes (9): FakeCustomer(), businessOf(), fewMany(), TestHigh(), writeCSV(), business, column, customer (+1 more)

### Community 111 - "start"
Cohesion: 0.17
Nodes (12): errMsg(), get(), start(), startOn(), TestFaithfulSpeaksStripe(), TestGenericDeniesEveryKey(), TestKeyInBodyIsExfiltration(), TestPlainHTTPRedirectsAndLogs() (+4 more)

### Community 112 - "NewTree"
Cohesion: 0.09
Nodes (14): newTree(), New(), in(), TestBuildChecksBind(), TestTreeBackupServer(), TestTreeEnvFileAndDeterminism(), TestTreeUnbound(), BcryptBody() (+6 more)

### Community 113 - "days_back"
Cohesion: 0.50
Nodes (4): high, low, medium, days_back

### Community 114 - "Layer"
Cohesion: 0.20
Nodes (9): Filetime(), der(), errorResponse(), header(), negTokenInit(), negTokenResp(), smb1Dialect(), smb2Dialect() (+1 more)

### Community 115 - "collections_abc"
Cohesion: 0.20
Nodes (7): fix_prompt(), persona_prompt(), token_glossary(), test_every_shipped_token_type_has_a_path_description(), test_fix_prompt_carries_errors_xml_and_schema(), test_persona_prompt_numbers_all_seeds_first_and_keeps_schema_braces(), test_seed_with_braces_is_not_a_format_slot_and_empty_seeds_fail()

### Community 116 - "build"
Cohesion: 0.20
Nodes (15): New(), build(), checkKeyPair(), files(), in(), persona(), registry(), spec() (+7 more)

### Community 117 - ".Build"
Cohesion: 0.18
Nodes (7): exampleLogin(), highFiles(), newGen(), projectName(), TestHighMatchesEnvExample(), gen, login

### Community 118 - "network"
Cohesion: 0.50
Nodes (4): network, high, low, medium

### Community 121 - "build"
Cohesion: 0.31
Nodes (10): Option, New(), build(), checkExported(), key(), TestHigh(), TestLow(), TestMedium() (+2 more)

### Community 129 - "start"
Cohesion: 0.15
Nodes (15): query(), result(), start(), tcp(), TestFaithful(), TestGenericRefusesAll(), TestParseRejects(), TestRefusedLogsWithoutAnswer() (+7 more)

### Community 130 - "Layer"
Cohesion: 0.24
Nodes (4): Serve(), exit(), newlines(), Layer

### Community 132 - "Flow"
Cohesion: 0.22
Nodes (8): collect.py, execute.py, Flow, Generator model, rights and references, npm scripts, plan.py, Setup, wear-gen

### Community 134 - "Layer"
Cohesion: 0.22
Nodes (6): confirm(), readTPKT(), connect(), TestGenericDeniesAndLogsLogins(), writeTPKT(), Layer

### Community 135 - "start"
Cohesion: 0.31
Nodes (10): New(), dial(), in(), negotiateRequest(), start(), TestBuildRejects(), TestChallengeNamesTheBoundDomain(), TestGenericDeniesAndLogsLogins() (+2 more)

### Community 137 - "CA"
Cohesion: 0.25
Nodes (3): serial(), selfSigned(), CA

### Community 138 - ".Build"
Cohesion: 0.40
Nodes (5): keepassCSV(), newGen(), sortedCredentials(), textList(), entry

## Knowledge Gaps
- **64 isolated node(s):** `BORG_RSH`, `AWS_ACCESS_KEY_ID`, `AWS_CONFIG_FILE`, `AWS_DEFAULT_REGION`, `AWS_PAGER` (+59 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 700 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **24 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Facts` connect `Facts` to `Chamber CLI & Compose`, `build`, `Test Runtimes & Fakes`, `plantLayer`, `start`, `File`, `.Build`, `Serve`, `openssh.go`, `Layer`, `aws_test.go`, `ftp_test.go`, `gitrepo.go`, `Build`, `NewRegistry`, `.Stop`, `.Secret`, `context.Context`, `build`, `build`, `checkLogin`, `build`, `build`, `.Issue`, `build`, `build`, `NewRand`, `start`, `check`, `build`, `writeCSV`, `fakeLayer`, `NewTree`, `build`, `.Build`, `build`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **What connects `BORG_RSH`, `AWS_ACCESS_KEY_ID`, `AWS_CONFIG_FILE` to the rest of the system?**
  _64 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Chamber CLI & Compose` be split into smaller, more focused modules?**
  _Cohesion score 0.12644320297951583 - nodes in this community are weakly interconnected._
- **Why does `Event` connect `Event` to `Chamber CLI & Compose`, `start`, `Layer`, `start`, `ntlm.go`, `handler`, `Layer`, `Test Runtimes & Fakes`, `net.Listener`, `context.Context`, `fakeLayer`, `start`, `Layer`, `Layer`, `Layer`, `Layer`, `client`, `Service`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **Should `plan.py` be split into smaller, more focused modules?**
  _Cohesion score 0.07142857142857142 - nodes in this community are weakly interconnected._
- **Why does `File` connect `File` to `Chamber CLI & Compose`, `build`, `Test Runtimes & Fakes`, `Config Validation Tests`, `openssh.go`, `Layer`, `gitrepo.go`, `NewRegistry`, `.Secret`, `context.Context`, `build`, `build`, `checkLogin`, `build`, `build`, `build`, `build`, `check`, `build`, `build`, `.Build`, `build`?**
  _High betweenness centrality (0.011) - this node is a cross-community bridge._
- **Should `Persona-gen npm Scripts` be split into smaller, more focused modules?**
  _Cohesion score 0.018691588785046728 - nodes in this community are weakly interconnected._