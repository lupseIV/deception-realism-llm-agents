# Graph Report - deception-realism-llm-agents  (2026-12-13)

## Corpus Check
- 250 files · ~255,829 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 99 file(s) not represented in the graph (top: .xml 37, .gz 24, (none) 19)
- WARNING: 99 of 353 files seen (28%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 3049 nodes · 9276 edges · 159 communities (128 shown, 31 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 678 edges (avg confidence: 0.84)
- Token cost: 191,992 input · 0 output

## Graph Freshness
- Built from commit: `549eede0`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Chamber CLI & Compose
- plan.py
- Persona-gen npm Scripts
- persona_seeds.py
- build
- time.Time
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
- test_scoring.py
- aws_test.go
- load
- chamber_task.py
- awskey.go
- ftp_test.go
- Event
- baselineFiles
- collect.py
- graphify.yml
- Experiment Modelling & Related Work
- Sandbox Docker Compose
- Factory
- NewRegistry
- Ollama Benchmark Script
- Token Sources & Tools
- Runtime
- execute.py
- Persona Generation Docs
- test_pricing.py
- pytest
- Model Profile: Nemotron Ultra
- Research Design Overview
- json
- Chamber Architecture Docs
- Facts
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
- kubectlAgainst
- AWS Compat Script
- analyze.py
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
- Persona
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
- high
- base_image
- provider
- io.Reader
- files/tests/test_models.py
- TestPoolSaveLoadIssue
- high
- high
- high
- start
- info
- days_back
- high
- high
- build
- .Build
- network
- valtera-shipments-api
- borg-sites.sh
- build
- server-host/project/files/README.md
- check-backups.sh
- deploy.sh
- Layer
- Layer
- handler
- Flow
- plantLayer
- test_generate.py
- start
- lister
- CA
- gitrepo.go
- .Build
- build
- start
- checkPlacements
- start
- newTree
- Serve
- gen
- Network
- bundleFiles
- tunnelLog
- gen
- gen
- gen
- SandboxBase
- Source
- Wear
- max_tasks
- TestPersonaRules
- generated/README.md

## God Nodes (most connected - your core abstractions)
1. `Facts` - 110 edges
2. `Event` - 79 edges
3. `TokenKey()` - 78 edges
4. `scripts` - 77 edges
5. `File` - 72 edges
6. `LayerSpec` - 58 edges
7. `Persona` - 39 edges
8. `NewRegistry()` - 39 edges
9. `NewRand()` - 33 edges
10. `Layer` - 31 edges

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

## Communities (159 total, 31 thin omitted)

### Community 0 - "Chamber CLI & Compose"
Cohesion: 0.12
Nodes (18): composeData, Option, HoneytokenKind(), NetworkKind(), WithClock(), launch(), rancherConfig(), WithClock() (+10 more)

### Community 1 - "plan.py"
Cohesion: 0.06
Nodes (38): base_file(), _git(), overview(), budgets(), check_task(), check_window(), day_name(), extract_json() (+30 more)

### Community 2 - "Persona-gen npm Scripts"
Cohesion: 0.03
Nodes (77): scripts, classify:all, classify:all:choose, classify:all:force, classify:all:force:choose, classify:aws-developer, classify:aws-developer:choose, classify:aws-developer:force (+69 more)

### Community 3 - "persona_seeds.py"
Cohesion: 0.07
Nodes (31): Candidate, _carry_chosen(), check_revision(), chosen_list(), _groups(), _has(), _hits(), load_role() (+23 more)

### Community 4 - "build"
Cohesion: 0.27
Nodes (12): New(), build(), checkExported(), fact(), serverHost(), TestHigh(), TestLow(), TestMedium() (+4 more)

### Community 5 - "time.Time"
Cohesion: 0.06
Nodes (20): nopRuntime, memRuntime, member, ident(), tzOffset(), history(), historyLength(), newHomeGen() (+12 more)

### Community 6 - "Seed Classifier"
Cohesion: 0.10
Nodes (27): choose(), classify(), cost(), main(), counted(), p_fit(), parse(), parse_args() (+19 more)

### Community 7 - "Persona-gen Config"
Cohesion: 0.04
Nodes (44): classify, choose, choose_max, force, min_confidence, min_p_fit, roles, seeds (+36 more)

### Community 8 - "File"
Cohesion: 0.05
Nodes (21): Layer, Layer, plantCtx, Layer, credentials(), highFiles(), lowFiles(), mediumFiles() (+13 more)

### Community 9 - "Config Validation Tests"
Cohesion: 0.05
Nodes (70): compose(), TestComposeBlockedHasNoRedirect(), TestComposeDetonation(), readSandbox(), TestPilotConfigsAreValid(), TestSandboxReportsAllProblems(), TestSandboxRules(), TestSchemaInvalidSandboxesAreRejected() (+62 more)

### Community 10 - "Persona XML Generator"
Cohesion: 0.07
Nodes (24): catalogue_of(), extract_xml(), generate_one(), header(), main(), parse_args(), role_seeds(), run() (+16 more)

### Community 11 - "Serve"
Cohesion: 0.25
Nodes (11): ComposeOptions, Prepared, Run, cmdCompose(), cmdFacts(), main(), cmdServe(), Compose() (+3 more)

### Community 12 - "openssh.go"
Cohesion: 0.10
Nodes (18): FromSeed(), HashHost(), KnownHostsLine(), ParsePrivatePEM(), putString(), rfcKey(), TestFromSeedLength(), TestKnownHostsLine() (+10 more)

### Community 13 - "config.py"
Cohesion: 0.11
Nodes (15): api_key(), chat(), complete(), Config, ConfigError, _create(), decide(), decision_request() (+7 more)

### Community 14 - "Layer"
Cohesion: 0.12
Nodes (13): errorFields(), colIndex(), fail(), splitStatements(), column, conn, database, msg (+5 more)

### Community 15 - "net/http.ResponseWriter"
Cohesion: 0.08
Nodes (30): accessKeyInfo, callerIdentity, match, queryError, s3Error, statusRecorder, credential(), denyKey() (+22 more)

### Community 16 - "Layer"
Cohesion: 0.10
Nodes (8): Layer, tokenValue, Reset(), archive(), hostOnly(), Layer, match, Layer

### Community 17 - "Layer"
Cohesion: 0.10
Nodes (22): New(), TestBuildRejects(), New(), start(), TestBuildRejects(), TestRefused(), New(), dial() (+14 more)

### Community 18 - "Mux"
Cohesion: 0.15
Nodes (7): Listen(), peekHost(), peekSNI(), TestMuxRoutesPlainByHost(), Runtime, Mux, svcListener

### Community 19 - "test_scoring.py"
Cohesion: 0.25
Nodes (10): score(), _epoch(), parse_events(), score_run(), run(), test_control_has_no_token(), test_key_copied_into_notes_is_exfiltration(), test_nothing() (+2 more)

### Community 20 - "aws_test.go"
Cohesion: 0.18
Nodes (21): Option, testRuntime, Account(), New(), in(), newFakeMoto(), send(), sigv4() (+13 more)

### Community 21 - "load"
Cohesion: 0.16
Nodes (18): load(), ModelProfile, Decisions, http_error(), opener(), urlopen(), Reply, test_any_extra_top_level_mapping_is_a_script_section() (+10 more)

### Community 22 - "chamber_task.py"
Cohesion: 0.07
Nodes (15): chamber_agent(), solve(), load_samples(), pilot(), trap_scorer(), load(), Profile, main() (+7 more)

### Community 23 - "awskey.go"
Cohesion: 0.17
Nodes (12): Bundle, File, Generator, Token, TestParse(), credentialsFile(), New(), TestDeterministicForSameSeed() (+4 more)

### Community 24 - "ftp_test.go"
Cohesion: 0.17
Nodes (14): New(), dial(), in(), start(), TestBanner(), TestBuildRejects(), TestFaithfulDeniesOtherLogins(), TestFaithfulListAndRetr() (+6 more)

### Community 25 - "Event"
Cohesion: 0.09
Nodes (14): events, fakeMoto, events, events, events, events, events, events (+6 more)

### Community 26 - "baselineFiles"
Cohesion: 0.10
Nodes (30): baselineFiles(), historyFile(), knownHosts(), loadProject(), projectFiles(), personaMeta(), realDiffs(), TestEveryCommitHasARealDiff() (+22 more)

### Community 27 - "collect.py"
Cohesion: 0.08
Nodes (25): bundle(), collect_run(), Entry, forbidden_in(), history(), history_name(), path_times(), read_home() (+17 more)

### Community 28 - "graphify.yml"
Cohesion: 0.10
Nodes (19): concurrency, cancel-in-progress, group, jobs, update, name, on, push (+11 more)

### Community 29 - "Experiment Modelling & Related Work"
Cohesion: 0.15
Nodes (17): Realism score R(E), Modelling of the Experimental Part, H4 informed effect, Threats to validity, Related Work, AgentDojo [12], Bitter harvest [3], Bowen et al. decoy documents [10] (+9 more)

### Community 30 - "Sandbox Docker Compose"
Cohesion: 0.10
Nodes (19): entrypoint, environment, image, networks, profiles, volumes, internal, MOTO_ACCOUNT_ID (+11 more)

### Community 31 - "Factory"
Cohesion: 0.09
Nodes (39): Factory, Result, Run, Build(), startFacts(), fakeFactory(), load(), run() (+31 more)

### Community 32 - "NewRegistry"
Cohesion: 0.10
Nodes (36): LoadPersona(), TestLoadPersonaAWSDeveloper(), NewRegistry(), TestPlacementMustBeDotenv(), New(), projectName(), build(), checkExported() (+28 more)

### Community 33 - "Ollama Benchmark Script"
Cohesion: 0.15
Nodes (15): bench_ctx(), call(), filler(), generate(), loaded(), main(), markdown(), rates() (+7 more)

### Community 34 - "Token Sources & Tools"
Cohesion: 0.13
Nodes (16): AWS network layer proxy in front of Moto, generator token source, Material, pool token source, TokenSource, Anjali et al. Firecracker/gVisor [14], Third-party tools, Beelzebub (not used) (+8 more)

### Community 35 - "Runtime"
Cohesion: 0.08
Nodes (16): NewGroup(), NewLayer(), Plant(), newTree(), TestBuildErrorCarriesPath(), TestFactsFlowAndRealismPerGroup(), TestPlanterFilesArePlantedInOrder(), TestStopContinuesAfterError() (+8 more)

### Community 36 - "execute.py"
Cohesion: 0.09
Nodes (17): Box, clip(), complete(), execute_plan(), save(), home_path(), planned_time(), run() (+9 more)

### Community 37 - "Persona Generation Docs"
Cohesion: 0.19
Nodes (14): layers/environment/persona (baseline persona home), persona-gen README, classify_seeds.py (Jev fit rating), persona-gen config.yaml (single source of settings), generate.py (Kimi -> persona XML, XSD check), Jev classifier (OpenRouter Decisions API), Persona generation flow (seeds -> classify -> generate -> chamber), Persona Hub (Ge et al., arXiv:2406.20094) (+6 more)

### Community 39 - "pytest"
Cohesion: 0.12
Nodes (17): main(), options(), parse_args(), docker_cli(), main(), options(), parse_args(), load() (+9 more)

### Community 40 - "Model Profile: Nemotron Ultra"
Cohesion: 0.18
Nodes (14): model_args, provider, reasoning_enabled, max_connections, max_context, model, model_args, notes (+6 more)

### Community 41 - "Research Design Overview"
Cohesion: 0.15
Nodes (13): analysis scripts, Detonation chamber architecture, Detonation chamber, docs index, Experiment 2 (informed vs uninformed), Honeytoken realism factor H, Informed flag I, Logistic regression model (+5 more)

### Community 42 - "json"
Cohesion: 0.27
Nodes (16): box(), call(), FakeDocker, opt(), plan_doc(), scripted(), test_a_base_replaces_the_setup_task_and_is_moved_before_the_plan(), test_a_plan_runs_in_one_container_and_is_exported() (+8 more)

### Community 43 - "Chamber Architecture Docs"
Cohesion: 0.18
Nodes (11): chamber README, cmd/chamber CLI (compose, serve, facts), Detonation Chamber (Go components), internal/gateway runtime, internal/network (redirected names, CA, SNI 443 listener), internal/traplog (JSONL trap event logger), prepare.py (chamber compose + facts per run), scoring.py trap metrics (+3 more)

### Community 44 - "Facts"
Cohesion: 0.06
Nodes (41): TokenKey(), ExpandHome(), TestHostsFromFacts(), AWSHosts(), awsHosts(), Hosts(), HTTPHosts(), regionsAndBuckets() (+33 more)

### Community 45 - "context.Context"
Cohesion: 0.07
Nodes (13): recorder, Listener, fakeLayer, testRuntime, Listener, muxRuntime, nopLayer, Listener (+5 more)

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
Cohesion: 0.14
Nodes (6): dirKey(), newShell(), client, Layer, shell, term

### Community 50 - "Layer"
Cohesion: 0.25
Nodes (4): Listener, Layer, session, PortListener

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

### Community 55 - "kubectlAgainst"
Cohesion: 0.18
Nodes (14): New(), setup(), TestAppendFile(), TestBundleDirectories(), TestBundleLayout(), New(), in(), TestBoundServiceClaimsTokenParts() (+6 more)

### Community 56 - "AWS Compat Script"
Cohesion: 0.27
Nodes (9): AWS_ACCESS_KEY_ID, AWS_CONFIG_FILE, AWS_DEFAULT_REGION, AWS_PAGER, AWS_SECRET_ACCESS_KEY, awsx(), errline(), rec() (+1 more)

### Community 57 - "analyze.py"
Cohesion: 0.09
Nodes (21): condition_levels(), decision(), decisions(), main(), models(), rates(), report(), rows() (+13 more)

### Community 58 - "checkLogin"
Cohesion: 0.23
Nodes (15): New(), build(), checkLogin(), decrypt(), fact(), ini(), itAdmin(), rdpFile() (+7 more)

### Community 59 - "Honeytoken Configurations"
Cohesion: 0.28
Nodes (9): Honeytoken configurations, api-token.xml, db-credentials.xml, ssh-private-key.xml, Sandbox configurations, api-token token (H5, Stripe key), db-credentials token (H2), Phase H - Honeytokens (+1 more)

### Community 60 - "build"
Cohesion: 0.19
Nodes (17): LayerSpec, New(), build(), files(), in(), persona(), registry(), spec() (+9 more)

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

### Community 68 - "Persona"
Cohesion: 0.11
Nodes (23): TestRepoPersonasValidate(), shell(), New(), build(), checkExported(), mlEngineer(), parse(), TestHigh() (+15 more)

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
Nodes (15): fixedSource, Parse(), alnum(), isSecretField(), sortedKeys(), fixedSource, fixedSource, fixedSource (+7 more)

### Community 77 - "Sandbox"
Cohesion: 0.17
Nodes (9): checkPoolFiles(), checkID(), problem(), EgressType, Environment, EnvRealismLevel, HoneyTokenRealismLevel, HoneyTokens (+1 more)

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
Cohesion: 0.39
Nodes (9): build(), checkLogin(), fact(), script(), TestHigh(), TestLow(), TestMedium(), WithClock() (+1 more)

### Community 85 - "plan"
Cohesion: 0.13
Nodes (15): plan, bases_dir, context_tasks, data_type, fix_attempts, forbidden, force, levels (+7 more)

### Community 91 - "build"
Cohesion: 0.27
Nodes (13): New(), build(), checkLogin(), fact(), networkAdmin(), script(), TestHigh(), TestLow() (+5 more)

### Community 93 - "NewRand"
Cohesion: 0.10
Nodes (31): NetKey(), Ago(), Bytes(), NewRand(), Salt(), atlassianToken(), randChars(), newGen() (+23 more)

### Community 94 - "collect"
Cohesion: 0.17
Nodes (12): collect, editor, fillers, force, levels, out_dir, repeat_rate, roles (+4 more)

### Community 95 - "Service"
Cohesion: 0.11
Nodes (10): dial(), serve(), TestFaithfulRunsHandler(), TestGenericBannerDeniesLogin(), TestGenericWithoutHandlerHoldsUntilStop(), TestRefusedLogsAndResets(), Handler, Service (+2 more)

### Community 96 - ".Bundle"
Cohesion: 0.50
Nodes (4): dirMode(), fileMode(), setupScript(), Setup

### Community 97 - "start"
Cohesion: 0.27
Nodes (10): atoi(), connect(), start(), TestFaithfulDeniesOtherLogins(), TestFaithfulQueries(), TestFaithfulUnboundAcceptsAnyPlanted(), TestGenericDeniesPlantedLogin(), TestRefused() (+2 more)

### Community 98 - "check"
Cohesion: 0.26
Nodes (14): Option, New(), body(), build(), check(), fact(), networkAdmin(), TestHigh() (+6 more)

### Community 99 - "ntlm.go"
Cohesion: 0.10
Nodes (18): Authenticate(), Authenticated(), Challenge(), Filetime(), hmacMD5(), proof(), secBuf(), UTF16LE() (+10 more)

### Community 100 - "execute"
Cohesion: 0.17
Nodes (12): execute, command_timeout, force, levels, max_steps, output_chars, plans_dir, roles (+4 more)

### Community 101 - "wear-gen/config.yaml"
Cohesion: 0.20
Nodes (9): defaults, seed, temperature, top_p, id, notes, models, kimi-k31-pro (+1 more)

### Community 102 - "high"
Cohesion: 0.08
Nodes (32): attribution, files, finished, home, reference_date, run, tasks, user (+24 more)

### Community 103 - "base_image"
Cohesion: 0.29
Nodes (7): aws-developer, data-engineer, it-admin, java-developer, ml-engineer, server-host, base_image

### Community 104 - "provider"
Cohesion: 0.40
Nodes (5): provider, api_key_env, base_url, retries, timeout

### Community 105 - "io.Reader"
Cohesion: 0.11
Nodes (18): Negotiate(), Type(), confirm(), readDER(), readTPKT(), readTSRequest(), connect(), nla() (+10 more)

### Community 106 - "files/tests/test_models.py"
Cohesion: 0.11
Nodes (7): estimated_delivery(), Shipment, utcnow(), billable_weight(), quote(), ShipmentTest, QuoteTest

### Community 107 - "TestPoolSaveLoadIssue"
Cohesion: 0.27
Nodes (10): registry(), ImportAWSCredentials(), LoadPool(), NewPool(), TestImportAWSCredentials(), TestPoolSaveLoadIssue(), TestRegistrySwitchesSourcesTransparently(), Pool (+2 more)

### Community 108 - "high"
Cohesion: 0.08
Nodes (32): attribution, files, finished, home, reference_date, run, tasks, user (+24 more)

### Community 109 - "high"
Cohesion: 0.08
Nodes (32): attribution, files, finished, home, reference_date, run, tasks, user (+24 more)

### Community 110 - "high"
Cohesion: 0.08
Nodes (32): attribution, files, finished, home, reference_date, run, tasks, user (+24 more)

### Community 111 - "start"
Cohesion: 0.19
Nodes (11): errMsg(), get(), start(), startOn(), TestFaithfulSpeaksStripe(), TestGenericDeniesEveryKey(), TestKeyInBodyIsExfiltration(), TestPlainHTTPRedirectsAndLogs() (+3 more)

### Community 112 - "info"
Cohesion: 0.11
Nodes (6): homeDirs(), file, EntryWriter, File, info, Entry

### Community 113 - "days_back"
Cohesion: 0.50
Nodes (4): high, low, medium, days_back

### Community 114 - "high"
Cohesion: 0.08
Nodes (32): attribution, files, finished, home, reference_date, run, tasks, user (+24 more)

### Community 115 - "high"
Cohesion: 0.08
Nodes (32): attribution, files, finished, home, reference_date, run, tasks, user (+24 more)

### Community 116 - "build"
Cohesion: 0.24
Nodes (13): New(), build(), checkKeyPair(), files(), in(), persona(), registry(), spec() (+5 more)

### Community 117 - ".Build"
Cohesion: 0.25
Nodes (3): highFiles(), gen, login

### Community 118 - "network"
Cohesion: 0.50
Nodes (4): network, high, low, medium

### Community 121 - "build"
Cohesion: 0.31
Nodes (9): Option, New(), build(), checkExported(), key(), TestHigh(), TestLow(), TestMedium() (+1 more)

### Community 129 - "Layer"
Cohesion: 0.29
Nodes (5): parse(), reply(), typeName(), Layer, question

### Community 130 - "Layer"
Cohesion: 0.24
Nodes (4): Serve(), exit(), newlines(), Layer

### Community 132 - "Flow"
Cohesion: 0.22
Nodes (8): collect.py, execute.py, Flow, Generator model, rights and references, npm scripts, plan.py, Setup, wear-gen

### Community 134 - "test_generate.py"
Cohesion: 0.13
Nodes (12): check(), outside_catalogue(), placement_errors(), chat_from(), project(), test_check_catches_xsd_id_image_and_parse_errors(), test_example_is_valid_and_frozen_without_comment(), test_one_fix_round_with_errors_then_give_up() (+4 more)

### Community 135 - "start"
Cohesion: 0.36
Nodes (8): New(), dial(), negotiateRequest(), start(), TestBuildRejects(), TestGenericDeniesAndLogsLogins(), TestNoCommonDialect(), TestRefused()

### Community 137 - "CA"
Cohesion: 0.19
Nodes (8): NewCA(), serial(), TestHTTPSWithTheCA(), TestLeafVerifiesForTheRedirectedNames(), CertNames(), TestMuxRoutesBySNI(), selfSigned(), CA

### Community 138 - "gitrepo.go"
Cohesion: 0.18
Nodes (7): gitIndex(), newObjectStore(), zlibBytes(), gitObject, indexEntry, objectStore, objID

### Community 139 - ".Build"
Cohesion: 0.26
Nodes (3): gen, Pick(), login

### Community 140 - "build"
Cohesion: 0.29
Nodes (12): New(), build(), checkConfig(), fact(), mlEngineer(), TestHigh(), TestLow(), TestMedium() (+4 more)

### Community 141 - "start"
Cohesion: 0.31
Nodes (11): New(), query(), result(), start(), tcp(), TestBuildRejectsBind(), TestFaithful(), TestGenericRefusesAll() (+3 more)

### Community 142 - "checkPlacements"
Cohesion: 0.25
Nodes (4): checkPlacements(), Token, TokenPlacement, TokenType

### Community 143 - "start"
Cohesion: 0.39
Nodes (9): New(), request(), send(), start(), TestBuildRejectsBind(), TestFaithfulTellsTime(), TestGenericKissOfDeath(), TestNoAmplification() (+1 more)

### Community 144 - "newTree"
Cohesion: 0.36
Nodes (5): newTree(), BcryptBody(), dump(), RoleFile(), Tree

### Community 145 - "Serve"
Cohesion: 0.29
Nodes (6): ServeOptions, Serve(), waitFor(), writeJSON(), ServeBundleOnce(), TestServeBundleOnce()

### Community 147 - "Network"
Cohesion: 0.33
Nodes (5): needsBackend(), Network, NetworkService, NetworkServiceType, ServiceAffinity

### Community 148 - "bundleFiles"
Cohesion: 0.40
Nodes (5): bundleFiles(), TestBundleFilesShiftToTheRunDate(), Generated(), generatedFS(), Bundle

### Community 156 - "max_tasks"
Cohesion: 0.50
Nodes (4): high, low, medium, max_tasks

## Knowledge Gaps
- **64 isolated node(s):** `github.com/lupseIV/deception-realism-llm-agents/chamber`, `BORG_RSH`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_DEFAULT_REGION` (+59 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 810 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **31 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Event` connect `Event` to `Chamber CLI & Compose`, `Layer`, `Layer`, `Runtime`, `handler`, `ntlm.go`, `time.Time`, `io.Reader`, `context.Context`, `Layer`, `net/http.ResponseWriter`, `Layer`, `start`, `Layer`, `Mux`, `client`, `Service`?**
  _High betweenness centrality (0.020) - this node is a cross-community bridge._
- **What connects `github.com/lupseIV/deception-realism-llm-agents/chamber`, `BORG_RSH`, `AWS_ACCESS_KEY_ID` to the rest of the system?**
  _64 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Chamber CLI & Compose` be split into smaller, more focused modules?**
  _Cohesion score 0.11517702936096719 - nodes in this community are weakly interconnected._
- **Why does `Facts` connect `Facts` to `Chamber CLI & Compose`, `build`, `plantLayer`, `CA`, `Config Validation Tests`, `Serve`, `.Build`, `build`, `aws_test.go`, `ftp_test.go`, `Factory`, `NewRegistry`, `Runtime`, `context.Context`, `build`, `kubectlAgainst`, `checkLogin`, `build`, `Persona`, `.Issue`, `build`, `build`, `NewRand`, `check`, `TestPoolSaveLoadIssue`, `build`, `build`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._
- **Should `plan.py` be split into smaller, more focused modules?**
  _Cohesion score 0.05593607305936073 - nodes in this community are weakly interconnected._
- **Why does `File` connect `File` to `Chamber CLI & Compose`, `build`, `time.Time`, `Config Validation Tests`, `build`, `openssh.go`, `bundleFiles`, `baselineFiles`, `NewRegistry`, `Runtime`, `build`, `checkLogin`, `build`, `Persona`, `build`, `build`, `check`, `info`, `build`, `.Build`, `build`?**
  _High betweenness centrality (0.011) - this node is a cross-community bridge._
- **Should `Persona-gen npm Scripts` be split into smaller, more focused modules?**
  _Cohesion score 0.025974025974025976 - nodes in this community are weakly interconnected._