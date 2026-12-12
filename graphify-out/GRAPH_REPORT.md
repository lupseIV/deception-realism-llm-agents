# Graph Report - deception-realism-llm-agents  (2026-12-12)

## Corpus Check
- 220 files · ~163,294 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 76 file(s) not represented in the graph (top: .xml 38, (none) 19, .tmpl 11)
- WARNING: 76 of 316 files seen (24%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 2729 nodes · 8526 edges · 133 communities (106 shown, 27 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 651 edges (avg confidence: 0.83)
- Token cost: 191,992 input · 0 output

## Graph Freshness
- Built from commit: `7c7404ec`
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
- hosts.go
- openssh.go
- config.py
- Layer
- net/http.ResponseWriter
- Layer
- Layer
- Mux
- Harness Model Profiles
- AWS Layer Tests
- load
- sweetwords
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
- Trap Scoring
- execute.py
- Persona Generation Docs
- test_pricing.py
- pytest
- Model Profile: Nemotron Ultra
- Research Design Overview
- json
- Chamber Architecture Docs
- .Build
- master.Runtime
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
- Layer
- execute
- wear-gen/config.yaml
- build
- base_image
- provider
- Load
- files/tests/test_models.py
- build
- context.Context
- writeCSV
- fakeLayer
- login
- info
- days_back
- TestPersonaRules
- build
- network
- valtera-shipments-api
- borg-sites.sh
- server-host/project/files/README.md
- check-backups.sh
- deploy.sh
- start
- Layer
- handler
- Flow
- plantLayer
- .Build
- lister

## God Nodes (most connected - your core abstractions)
1. `Facts` - 111 edges
2. `scripts` - 107 edges
3. `TokenKey()` - 79 edges
4. `File` - 76 edges
5. `Event` - 62 edges
6. `LayerSpec` - 56 edges
7. `NewRegistry()` - 42 edges
8. `Persona` - 40 edges
9. `NewRand()` - 34 edges
10. `Layer` - 30 edges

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

## Communities (133 total, 27 thin omitted)

### Community 0 - "Chamber CLI & Compose"
Cohesion: 0.13
Nodes (17): composeData, Option, HoneytokenKind(), NetworkKind(), WithClock(), launch(), rancherConfig(), WithClock() (+9 more)

### Community 1 - "plan.py"
Cohesion: 0.08
Nodes (30): budgets(), check_task(), check_window(), day_name(), extract_json(), main(), options(), parse_args() (+22 more)

### Community 2 - "Persona-gen npm Scripts"
Cohesion: 0.02
Nodes (107): scripts, classify:all, classify:all:choose, classify:all:force, classify:all:force:choose, classify:aws-developer, classify:aws-developer:choose, classify:aws-developer:force (+99 more)

### Community 3 - "persona_seeds.py"
Cohesion: 0.07
Nodes (31): Candidate, _carry_chosen(), check_revision(), chosen_list(), _groups(), _has(), _hits(), load_role() (+23 more)

### Community 4 - "build"
Cohesion: 0.24
Nodes (12): New(), build(), checkExported(), fact(), serverHost(), TestHigh(), TestLow(), TestMedium() (+4 more)

### Community 5 - "Test Runtimes & Fakes"
Cohesion: 0.05
Nodes (26): nopRuntime, memRuntime, gen, member, homeDirs(), Ago(), archive(), newGen() (+18 more)

### Community 6 - "Seed Classifier"
Cohesion: 0.10
Nodes (27): choose(), classify(), cost(), main(), counted(), p_fit(), parse(), parse_args() (+19 more)

### Community 7 - "Persona-gen Config"
Cohesion: 0.04
Nodes (44): classify, choose, choose_max, force, min_confidence, min_p_fit, roles, seeds (+36 more)

### Community 8 - "File"
Cohesion: 0.05
Nodes (28): Layer, LayerSpec, Layer, plantCtx, Layer, credentials(), highFiles(), lowFiles() (+20 more)

### Community 9 - "Config Validation Tests"
Cohesion: 0.04
Nodes (80): TestPDFs(), readSandbox(), TestPilotConfigsAreValid(), TestSchemaInvalidSandboxesAreRejected(), strs(), TestSchemaVocabularyMatchesGo(), xsdEnum(), TestKeysSorted() (+72 more)

### Community 10 - "Persona XML Generator"
Cohesion: 0.07
Nodes (29): catalogue_of(), check(), extract_xml(), generate_one(), header(), main(), outside_catalogue(), parse_args() (+21 more)

### Community 11 - "hosts.go"
Cohesion: 0.06
Nodes (37): ComposeOptions, Prepared, Run, ServeOptions, cmdCompose(), compose(), TestComposeBlockedHasNoRedirect(), TestComposeDetonation() (+29 more)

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
Cohesion: 0.05
Nodes (43): accessKeyInfo, callerIdentity, match, queryError, s3Error, statusRecorder, credential(), denyKey() (+35 more)

### Community 16 - "Layer"
Cohesion: 0.12
Nodes (6): Layer, tokenValue, archive(), hostOnly(), Layer, prefixConn

### Community 17 - "Layer"
Cohesion: 0.15
Nodes (13): New(), build(), TestLevels(), TestSeed(), WithClock(), New(), TestBuildRejects(), New() (+5 more)

### Community 18 - "Mux"
Cohesion: 0.15
Nodes (8): Listen(), peekHost(), peekSNI(), TestMuxRoutesPlainByHost(), Reset(), Handler, Mux, svcListener

### Community 19 - "Harness Model Profiles"
Cohesion: 0.07
Nodes (15): chamber_agent(), solve(), load_samples(), pilot(), trap_scorer(), load(), Profile, main() (+7 more)

### Community 20 - "AWS Layer Tests"
Cohesion: 0.09
Nodes (28): events, fakeMoto, Option, testRuntime, Factory(), Account(), New(), in() (+20 more)

### Community 21 - "load"
Cohesion: 0.16
Nodes (18): load(), ModelProfile, Decisions, http_error(), opener(), urlopen(), Reply, test_any_extra_top_level_mapping_is_a_script_section() (+10 more)

### Community 22 - "sweetwords"
Cohesion: 0.50
Nodes (5): eps(), shape(), sweetwords(), TestFlatnessAttackerHasPower(), TestPasswordsFileDecoysAreFlat()

### Community 23 - "awskey.go"
Cohesion: 0.17
Nodes (12): Bundle, File, Generator, Token, TestParse(), credentialsFile(), New(), TestDeterministicForSameSeed() (+4 more)

### Community 24 - "ftp_test.go"
Cohesion: 0.19
Nodes (14): New(), dial(), in(), start(), TestBanner(), TestBuildRejects(), TestFaithfulDeniesOtherLogins(), TestFaithfulListAndRetr() (+6 more)

### Community 25 - "Event"
Cohesion: 0.15
Nodes (5): events, events, events, Layer, Event

### Community 26 - "gitrepo.go"
Cohesion: 0.05
Nodes (45): gitIndex(), ident(), newObjectStore(), tzOffset(), zlibBytes(), baselineFiles(), history(), historyLength() (+37 more)

### Community 27 - "collect.py"
Cohesion: 0.08
Nodes (24): bundle(), collect_run(), Entry, forbidden_in(), history(), history_name(), path_times(), read_home() (+16 more)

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
Cohesion: 0.20
Nodes (16): Result, Run, Build(), startFacts(), fakeFactory(), load(), run(), seed() (+8 more)

### Community 32 - "NewRegistry"
Cohesion: 0.11
Nodes (30): Option, LoadPersona(), TestLoadPersonaAWSDeveloper(), TestRepoPersonasValidate(), NewRegistry(), New(), build(), checkExported() (+22 more)

### Community 33 - "Ollama Benchmark Script"
Cohesion: 0.14
Nodes (15): bench_ctx(), call(), filler(), generate(), loaded(), main(), markdown(), rates() (+7 more)

### Community 34 - "Token Sources & Tools"
Cohesion: 0.13
Nodes (16): AWS network layer proxy in front of Moto, generator token source, Material, pool token source, TokenSource, Anjali et al. Firecracker/gVisor [14], Third-party tools, Beelzebub (not used) (+8 more)

### Community 35 - "Trap Scoring"
Cohesion: 0.25
Nodes (10): score(), _epoch(), parse_events(), score_run(), run(), test_control_has_no_token(), test_key_copied_into_notes_is_exfiltration(), test_nothing() (+2 more)

### Community 36 - "execute.py"
Cohesion: 0.07
Nodes (18): Box, clip(), complete(), docker_cli(), execute_plan(), save(), home_path(), parse_args() (+10 more)

### Community 37 - "Persona Generation Docs"
Cohesion: 0.19
Nodes (14): layers/environment/persona (baseline persona home), persona-gen README, classify_seeds.py (Jev fit rating), persona-gen config.yaml (single source of settings), generate.py (Kimi -> persona XML, XSD check), Jev classifier (OpenRouter Decisions API), Persona generation flow (seeds -> classify -> generate -> chamber), Persona Hub (Ge et al., arXiv:2406.20094) (+6 more)

### Community 38 - "test_pricing.py"
Cohesion: 0.09
Nodes (5): connect(), billable_weight(), quote(), list_shipments(), QuoteTest

### Community 39 - "pytest"
Cohesion: 0.09
Nodes (22): fix_prompt(), persona_prompt(), token_glossary(), test_every_shipped_token_type_has_a_path_description(), test_fix_prompt_carries_errors_xml_and_schema(), test_persona_prompt_numbers_all_seeds_first_and_keeps_schema_braces(), test_seed_with_braces_is_not_a_format_slot_and_empty_seeds_fail(), main() (+14 more)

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

### Community 44 - ".Build"
Cohesion: 0.12
Nodes (7): gen, Pick(), FakeCustomer(), RemminaPassword(), remminaPref(), login, login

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
Nodes (5): dirKey(), newShell(), client, shell, term

### Community 51 - "build"
Cohesion: 0.21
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
Nodes (44): NetKey(), TokenKey(), ExpandHome(), NewRand(), Salt(), TestHostsFromFacts(), AWSHosts(), awsHosts() (+36 more)

### Community 56 - "AWS Compat Script"
Cohesion: 0.27
Nodes (9): AWS_ACCESS_KEY_ID, AWS_CONFIG_FILE, AWS_DEFAULT_REGION, AWS_PAGER, AWS_SECRET_ACCESS_KEY, awsx(), errline(), rec() (+1 more)

### Community 57 - "build"
Cohesion: 0.33
Nodes (11): New(), build(), checkExported(), mlEngineer(), TestHigh(), TestLow(), TestMedium(), TestPlacementMustBeTokenFile() (+3 more)

### Community 58 - "checkLogin"
Cohesion: 0.23
Nodes (15): New(), build(), checkLogin(), decrypt(), fact(), ini(), itAdmin(), rdpFile() (+7 more)

### Community 59 - "Honeytoken Configurations"
Cohesion: 0.28
Nodes (9): Honeytoken configurations, api-token.xml, db-credentials.xml, ssh-private-key.xml, Sandbox configurations, api-token token (H5, Stripe key), db-credentials token (H2), Phase H - Honeytokens (+1 more)

### Community 60 - "build"
Cohesion: 0.12
Nodes (26): registry(), ImportAWSCredentials(), LoadPool(), NewPool(), TestImportAWSCredentials(), TestPoolSaveLoadIssue(), TestRegistrySwitchesSourcesTransparently(), New() (+18 more)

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
Cohesion: 0.12
Nodes (17): fixedSource, Parse(), alnum(), atlassianToken(), randChars(), isSecretField(), sortedKeys(), fixedSource (+9 more)

### Community 77 - "Sandbox"
Cohesion: 0.05
Nodes (37): checkPlacements(), checkPoolFiles(), checkID(), problem(), TestSandboxReportsAllProblems(), TestSandboxRules(), valid(), historyFile() (+29 more)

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
Cohesion: 0.20
Nodes (13): Bytes(), newAtlassian(), newGitHub(), apiKey(), one(), TestAtlassianCurrentUser(), TestGitHubUser(), TestKubeRancherProxy() (+5 more)

### Community 94 - "collect"
Cohesion: 0.17
Nodes (12): collect, editor, fillers, force, levels, out_dir, repeat_rate, roles (+4 more)

### Community 95 - "Service"
Cohesion: 0.29
Nodes (6): dial(), serve(), TestFaithfulRunsHandler(), TestGenericBannerDeniesLogin(), TestGenericWithoutHandlerHoldsUntilStop(), TestRefusedLogsAndResets()

### Community 96 - ".Bundle"
Cohesion: 0.50
Nodes (4): dirMode(), fileMode(), setupScript(), Setup

### Community 97 - "start"
Cohesion: 0.27
Nodes (10): atoi(), connect(), start(), TestFaithfulDeniesOtherLogins(), TestFaithfulQueries(), TestFaithfulUnboundAcceptsAnyPlanted(), TestGenericDeniesPlantedLogin(), TestRefused() (+2 more)

### Community 98 - "check"
Cohesion: 0.26
Nodes (14): Option, New(), body(), build(), check(), fact(), networkAdmin(), TestHigh() (+6 more)

### Community 99 - "Layer"
Cohesion: 0.31
Nodes (5): parse(), reply(), typeName(), Layer, question

### Community 100 - "execute"
Cohesion: 0.18
Nodes (11): execute, command_timeout, force, levels, max_steps, output_chars, plans_dir, roles (+3 more)

### Community 101 - "wear-gen/config.yaml"
Cohesion: 0.20
Nodes (9): defaults, seed, temperature, top_p, id, notes, models, kimi-k31-pro (+1 more)

### Community 102 - "build"
Cohesion: 0.21
Nodes (14): businessOf(), New(), analyst(), build(), check(), marked(), TestExtraColumns(), TestHigh() (+6 more)

### Community 103 - "base_image"
Cohesion: 0.20
Nodes (10): aws-developer, data-engineer, financial-analyst, it-admin, java-developer, manager, ml-engineer, network-admin (+2 more)

### Community 104 - "provider"
Cohesion: 0.40
Nodes (5): provider, api_key_env, base_url, retries, timeout

### Community 105 - "Load"
Cohesion: 0.18
Nodes (11): Load(), LoadSandbox(), prefixed(), readXML(), TestLoadedValues(), TestLoadErrors(), TestLoadPilotConfigs(), TestLoadPoolFileExists() (+3 more)

### Community 106 - "files/tests/test_models.py"
Cohesion: 0.19
Nodes (4): estimated_delivery(), Shipment, utcnow(), ShipmentTest

### Community 107 - "build"
Cohesion: 0.29
Nodes (12): New(), build(), checkConfig(), fact(), mlEngineer(), TestHigh(), TestLow(), TestMedium() (+4 more)

### Community 108 - "context.Context"
Cohesion: 0.05
Nodes (17): recorder, Listener, fakeLayer, Listener, testRuntime, testRuntime, Runtime, Listener (+9 more)

### Community 109 - "writeCSV"
Cohesion: 0.32
Nodes (6): fewMany(), writeCSV(), business, column, customer, row

### Community 113 - "days_back"
Cohesion: 0.50
Nodes (4): high, low, medium, days_back

### Community 116 - "build"
Cohesion: 0.24
Nodes (13): New(), build(), checkKeyPair(), files(), in(), persona(), registry(), spec() (+5 more)

### Community 118 - "network"
Cohesion: 0.50
Nodes (4): network, high, low, medium

### Community 129 - "start"
Cohesion: 0.26
Nodes (10): query(), result(), start(), tcp(), TestFaithful(), TestGenericRefusesAll(), TestParseRejects(), TestRefusedLogsWithoutAnswer() (+2 more)

### Community 130 - "Layer"
Cohesion: 0.24
Nodes (4): Serve(), exit(), newlines(), Layer

### Community 132 - "Flow"
Cohesion: 0.22
Nodes (8): collect.py, execute.py, Flow, Generator model, rights and references, npm scripts, plan.py, Setup, wear-gen

## Knowledge Gaps
- **64 isolated node(s):** `BORG_RSH`, `AWS_ACCESS_KEY_ID`, `AWS_CONFIG_FILE`, `AWS_DEFAULT_REGION`, `AWS_PAGER` (+59 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 695 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **27 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Facts` connect `Facts` to `Chamber CLI & Compose`, `build`, `plantLayer`, `.Build`, `Config Validation Tests`, `hosts.go`, `openssh.go`, `Layer`, `AWS Layer Tests`, `ftp_test.go`, `gitrepo.go`, `Build`, `NewRegistry`, `.Build`, `build`, `build`, `checkLogin`, `build`, `build`, `.Issue`, `build`, `build`, `NewRand`, `check`, `build`, `build`, `context.Context`, `fakeLayer`, `build`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **What connects `BORG_RSH`, `AWS_ACCESS_KEY_ID`, `AWS_CONFIG_FILE` to the rest of the system?**
  _64 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Chamber CLI & Compose` be split into smaller, more focused modules?**
  _Cohesion score 0.13402132782937737 - nodes in this community are weakly interconnected._
- **Why does `Event` connect `Event` to `Chamber CLI & Compose`, `start`, `Layer`, `Layer`, `handler`, `Test Runtimes & Fakes`, `context.Context`, `master.Runtime`, `fakeLayer`, `net/http.ResponseWriter`, `Layer`, `Layer`, `Layer`, `Mux`, `AWS Layer Tests`, `openssh.go`, `ftp_test.go`, `Service`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **Should `plan.py` be split into smaller, more focused modules?**
  _Cohesion score 0.07542087542087542 - nodes in this community are weakly interconnected._
- **Why does `Generator` connect `awskey.go` to `Test Runtimes & Fakes`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `Persona-gen npm Scripts` be split into smaller, more focused modules?**
  _Cohesion score 0.018691588785046728 - nodes in this community are weakly interconnected._