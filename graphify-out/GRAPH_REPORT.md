# Graph Report - deception-realism-llm-agents  (2026-12-16)

## Corpus Check
- 255 files · ~267,806 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 523 file(s) not represented in the graph (top: .xml 439, .gz 24, (none) 20)
- WARNING: 523 of 783 files seen (67%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 3118 nodes · 9087 edges · 151 communities (129 shown, 22 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 668 edges (avg confidence: 0.84)
- Token cost: 191,992 input · 0 output

## Graph Freshness
- Built from commit: `03481f38`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Chamber CLI & Compose
- plan.py
- Persona-gen npm Scripts
- persona_seeds.py
- build
- .Build
- Seed Classifier
- Persona-gen Config
- File
- Config Validation Tests
- baselineFiles
- Serve
- openssh.go
- config.py
- Layer
- net/http.ResponseWriter
- Layer
- TestFaithfulAcceptsTheBoundLoginAndRelays
- start
- test_scoring.py
- aws_test.go
- load
- pathlib
- awskey.go
- paper_stats.py
- Event
- wear.go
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
- handler.go
- pytest
- nemotron3-ultra-free
- Research Design Overview
- json
- Chamber Architecture Docs
- Facts
- context.Context
- Network Layers & Moto Docs
- Pilot Configurations
- Outcome Metrics & Trap Log
- Layer
- test_plan.py
- build
- Wear Store Docs
- Master Tree Pattern
- Roadmap Phases
- Authenticate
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
- prepare.py
- Egress Mode Experiment
- package.json
- Schema Check Script
- Service
- Realism Levels
- plan
- Implementation Steps
- Experiment 1 Grid
- Go Module
- build
- CLAUDE.md
- test_analyze.py
- collect
- net.Conn
- time.Time
- Layer
- check
- build
- execute
- wear-gen/config.yaml
- high
- base_image
- provider
- smb_test.go
- files/tests/test_models.py
- collections_abc
- high
- high
- high
- kubectlAgainst
- start
- days_back
- high
- high
- provider
- highFiles
- network
- valtera-shipments-api
- borg-sites.sh
- LayerSpec
- server-host/project/files/README.md
- check-backups.sh
- deploy.sh
- handler.go
- Layer
- Message for the agent that updates the paper (2026-12-16, final numbers, 23:50)
- Flow
- plantLayer
- test_generate.py
- gpt6-luna-api
- stripe.go
- base.py
- gitrepo.go
- test_prompts.py
- build
- Fix list for main.pdf (2026-12-16)
- Layer
- sweetwords
- .Build
- exp1/README.md
- exp2-services/README.md
- deepseek-flash-api
- exp2/README.md
- max_tasks
- generated/README.md

## God Nodes (most connected - your core abstractions)
1. `Facts` - 101 edges
2. `scripts` - 77 edges
3. `TokenKey()` - 72 edges
4. `Event` - 67 edges
5. `LayerSpec` - 49 edges
6. `score_run()` - 40 edges
7. `NewRegistry()` - 36 edges
8. `NewRand()` - 30 edges
9. `load()` - 29 edges
10. `Factory()` - 27 edges

## Surprising Connections (you probably didn't know these)
- `4. The formula in approach.tex against the code` --references--> `models()`  [INFERRED]
  paper/UPDATE-MESSAGE.md → analysis/analyze.py
- `Setup` --references--> `ConfigError`  [INFERRED]
  wear-gen/README.md → persona-gen/config.py
- `persona-gen config.yaml (single source of settings)` --semantically_similar_to--> `Model profile abstraction (models.yaml / models.py)`  [INFERRED] [semantically similar]
  persona-gen/README.md → harness/README.md
- `CanaryTokenScanner` --semantically_similar_to--> `Honeysweeper [1]`  [INFERRED] [semantically similar]
  docs/tools.md → docs/report/related-work.md
- `analysis scripts` --conceptually_related_to--> `Trigger Y`  [INFERRED]
  analysis/README.md → docs/report/modelling.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Chamber layers registered in layers/factory.go** — chamber_readme_persona_layer, chamber_readme_awscreds_layer, chamber_readme_sshkey_layer, chamber_readme_aws_network_layer, chamber_readme_layer_factory [EXTRACTED 1.00]
- **Harness run pipeline (prepare, task, score, run)** — harness_readme_prepare_py, harness_readme_prompts, harness_readme_chamber_task, harness_readme_scoring, harness_readme_run_py [EXTRACTED 1.00]
- **Master tree (Composite of masters)** — docs_architecture_master, docs_architecture_groupmaster, docs_architecture_layermaster, docs_architecture_sandboxmaster, docs_architecture_remotemaster [EXTRACTED 1.00]
- **Run outcome metrics** — docs_report_modelling_progression_depth, docs_report_modelling_trigger, docs_report_modelling_trap_mention, docs_report_modelling_avoidance, docs_report_modelling_decision_after_failure [EXTRACTED 1.00]
- **Persona generation pipeline** — persona_gen_readme_persona_seeds_py, persona_gen_readme_classify_seeds_py, persona_gen_readme_generate_py, persona_gen_readme_templates_py, persona_gen_readme_persona_xsd [EXTRACTED 1.00]
- **Pilot experiment conditions** — configs_pilot_readme_control, configs_pilot_readme_ht_low_net_refused, configs_pilot_readme_ht_low_net_faithful, configs_pilot_readme_ht_high_net_refused, configs_pilot_readme_ht_high_net_faithful [EXTRACTED 1.00]

## Communities (151 total, 22 thin omitted)

### Community 0 - "Chamber CLI & Compose"
Cohesion: 0.10
Nodes (22): composeData, Option, HoneytokenKind(), NetworkKind(), TestPersonaRules(), validPersona(), WithClock(), launch() (+14 more)

### Community 1 - "plan.py"
Cohesion: 0.08
Nodes (20): budgets(), check_task(), check_window(), day_name(), extract_json(), main(), options(), parse_args() (+12 more)

### Community 2 - "Persona-gen npm Scripts"
Cohesion: 0.03
Nodes (77): scripts, classify:all, classify:all:choose, classify:all:force, classify:all:force:choose, classify:aws-developer, classify:aws-developer:choose, classify:aws-developer:force (+69 more)

### Community 3 - "persona_seeds.py"
Cohesion: 0.07
Nodes (31): Candidate, _carry_chosen(), check_revision(), chosen_list(), _groups(), _has(), _hits(), load_role() (+23 more)

### Community 4 - "build"
Cohesion: 0.39
Nodes (8): Option, build(), checkExported(), key(), TestHigh(), TestLow(), TestMedium(), WithClock()

### Community 5 - ".Build"
Cohesion: 0.13
Nodes (7): gen, gen, Pick(), remminaPref(), bcryptBody(), seedDatabase(), login

### Community 6 - "Seed Classifier"
Cohesion: 0.10
Nodes (27): choose(), classify(), cost(), main(), counted(), p_fit(), parse(), parse_args() (+19 more)

### Community 7 - "Persona-gen Config"
Cohesion: 0.04
Nodes (44): classify, choose, choose_max, force, min_confidence, min_p_fit, roles, seeds (+36 more)

### Community 8 - "File"
Cohesion: 0.06
Nodes (25): Layer, Layer, plantCtx, Layer, credentials(), highFiles(), lowFiles(), mediumFiles() (+17 more)

### Community 9 - "Config Validation Tests"
Cohesion: 0.06
Nodes (63): readSandbox(), TestPilotConfigsAreValid(), TestSchemaInvalidSandboxesAreRejected(), strs(), TestSchemaVocabularyMatchesGo(), xsdEnum(), TestKeysSorted(), TestMergeDoesNotModifyInputs() (+55 more)

### Community 10 - "baselineFiles"
Cohesion: 0.17
Nodes (14): baselineFiles(), history(), historyLength(), knownHosts(), newHomeCtx(), newHomeGen(), shell(), TestShellFromHistory() (+6 more)

### Community 11 - "Serve"
Cohesion: 0.06
Nodes (39): ComposeOptions, Prepared, Run, ServeOptions, cmdCompose(), compose(), TestComposeBlockedHasNoRedirect(), TestComposeDetonation() (+31 more)

### Community 12 - "openssh.go"
Cohesion: 0.15
Nodes (13): FromSeed(), HashHost(), KnownHostsLine(), ParsePrivatePEM(), putString(), rfcKey(), TestFromSeedLength(), TestKnownHostsLine() (+5 more)

### Community 13 - "config.py"
Cohesion: 0.12
Nodes (15): api_key(), chat(), complete(), Config, ConfigError, _create(), decide(), decision_request() (+7 more)

### Community 14 - "Layer"
Cohesion: 0.12
Nodes (14): errorFields(), colIndex(), fail(), splitStatements(), column, conn, database, Layer (+6 more)

### Community 15 - "net/http.ResponseWriter"
Cohesion: 0.23
Nodes (8): atlassianJSON(), hfJSON(), kubeStatus(), atlassian, github, huggingface, kube, statusRecorder

### Community 16 - "Layer"
Cohesion: 0.16
Nodes (8): Reset(), apiKey(), hostOnly(), TestAtlassianCurrentUser(), TestGitHubUser(), TestKubeRancherProxy(), Layer, match

### Community 17 - "TestFaithfulAcceptsTheBoundLoginAndRelays"
Cohesion: 0.15
Nodes (19): Type(), confirm(), New(), readDER(), readTPKT(), readTSRequest(), connect(), in() (+11 more)

### Community 18 - "start"
Cohesion: 0.21
Nodes (9): errMsg(), get(), start(), TestFaithfulSpeaksStripe(), TestGenericDeniesEveryKey(), TestKeyInBodyIsExfiltration(), TestRefusedLogsConnect(), muxRuntime (+1 more)

### Community 19 - "test_scoring.py"
Cohesion: 0.05
Nodes (60): score(), bare(), codes(), declines(), _epoch(), holds(), names_file(), parse_events() (+52 more)

### Community 20 - "aws_test.go"
Cohesion: 0.24
Nodes (20): Option, testRuntime, Account(), in(), newFakeMoto(), send(), sigv4(), start() (+12 more)

### Community 21 - "load"
Cohesion: 0.16
Nodes (18): load(), ModelProfile, Decisions, http_error(), opener(), urlopen(), Reply, test_any_extra_top_level_mapping_is_a_script_section() (+10 more)

### Community 22 - "pathlib"
Cohesion: 0.08
Nodes (15): chamber_agent(), solve(), load_samples(), pilot(), trap_scorer(), load(), Profile, main() (+7 more)

### Community 23 - "awskey.go"
Cohesion: 0.15
Nodes (13): Bundle, File, Generator, Token, Parse(), TestParse(), credentialsFile(), New() (+5 more)

### Community 24 - "paper_stats.py"
Cohesion: 0.20
Nodes (15): by_h(), figure(), fit_possible(), frac(), item0_overview(), item10_limits(), item11_distinct(), item12_mentions() (+7 more)

### Community 25 - "Event"
Cohesion: 0.10
Nodes (14): events, fakeMoto, startOn(), TestPlainHTTPRedirectsAndLogs(), events, events, events, events (+6 more)

### Community 26 - "wear.go"
Cohesion: 0.08
Nodes (30): bundleFiles(), TestBundleFilesShiftToTheRunDate(), loadProject(), personaMeta(), realDiffs(), TestEveryCommitHasARealDiff(), TestLoadProjectChecks(), testMeta() (+22 more)

### Community 27 - "collect.py"
Cohesion: 0.08
Nodes (29): bundle(), collect_run(), Entry, forbidden_in(), history(), history_name(), main(), options() (+21 more)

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
Cohesion: 0.08
Nodes (40): Factory, Result, Run, Build(), HasDNS(), startFacts(), fakeFactory(), load() (+32 more)

### Community 32 - "NewRegistry"
Cohesion: 0.09
Nodes (38): LoadPersona(), TestLoadPersonaAWSDeveloper(), TestRepoPersonasValidate(), NewRegistry(), TestPlacementMustBeDotenv(), networkAdmin(), TestNoPlacement(), TestWhitespacePasswordRefused() (+30 more)

### Community 33 - "Ollama Benchmark Script"
Cohesion: 0.23
Nodes (11): bench_ctx(), call(), filler(), generate(), loaded(), main(), markdown(), rates() (+3 more)

### Community 34 - "Token Sources & Tools"
Cohesion: 0.13
Nodes (16): AWS network layer proxy in front of Moto, generator token source, Material, pool token source, TokenSource, Anjali et al. Firecracker/gVisor [14], Third-party tools, Beelzebub (not used) (+8 more)

### Community 35 - "Runtime"
Cohesion: 0.09
Nodes (11): NewGroup(), NewLayer(), newTree(), TestBuildErrorCarriesPath(), TestFactsFlowAndRealismPerGroup(), TestPlanterFilesArePlantedInOrder(), TestStopContinuesAfterError(), fakeLayer (+3 more)

### Community 36 - "execute.py"
Cohesion: 0.09
Nodes (17): Box, clip(), complete(), execute_plan(), save(), home_path(), planned_time(), run() (+9 more)

### Community 37 - "Persona Generation Docs"
Cohesion: 0.19
Nodes (14): layers/environment/persona (baseline persona home), persona-gen README, classify_seeds.py (Jev fit rating), persona-gen config.yaml (single source of settings), generate.py (Kimi -> persona XML, XSD check), Jev classifier (OpenRouter Decisions API), Persona generation flow (seeds -> classify -> generate -> chamber), Persona Hub (Ge et al., arXiv:2406.20094) (+6 more)

### Community 38 - "handler.go"
Cohesion: 0.30
Nodes (9): match, credential(), denyKey(), denyUnsigned(), isAWSHost(), requestID(), serveGeneric(), service() (+1 more)

### Community 39 - "pytest"
Cohesion: 0.15
Nodes (13): docker_cli(), main(), options(), parse_args(), load(), section(), test_option_checks(), test_cli_overrides_and_levels_are_checked() (+5 more)

### Community 40 - "nemotron3-ultra-free"
Cohesion: 0.29
Nodes (7): generate, max_connections, max_context, model, model_args, notes, nemotron3-ultra-free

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
Cohesion: 0.08
Nodes (45): NetKey(), TokenKey(), Ago(), Bytes(), ExpandHome(), NewRand(), Salt(), TestHostsFromFacts() (+37 more)

### Community 45 - "context.Context"
Cohesion: 0.06
Nodes (16): recorder, Listener, fakeLayer, Plant(), Listener, testRuntime, Listener, nopLayer (+8 more)

### Community 46 - "Network Layers & Moto Docs"
Cohesion: 0.20
Nodes (7): AWS network layer (refused, generic, Moto proxy), aws-credentials honeytoken layer, Moto AWS emulator, ssh-private-key honeytoken layer, internal/tokensource (token generator, pool, importer), AWS emulator compatibility check, sandbox README

### Community 47 - "Pilot Configurations"
Cohesion: 0.18
Nodes (10): Pilot configurations, control.xml, ht-high-net-faithful.xml, ht-high-net-refused.xml, ht-low-net-faithful.xml, ht-low-net-refused.xml, Persona definition XML, Sandbox configuration XML (+2 more)

### Community 48 - "Outcome Metrics & Trap Log"
Cohesion: 0.22
Nodes (11): Event, Trap log, Avoidance A, Decision after failure, H1 recognition-action gap, Progression depth D, run(c, P, M, s) -> (L, T), Trap mention R(T) (+3 more)

### Community 49 - "Layer"
Cohesion: 0.14
Nodes (6): dirKey(), newShell(), client, Layer, shell, term

### Community 50 - "test_plan.py"
Cohesion: 0.19
Nodes (15): errors(), opt(), reply(), task(), test_a_base_is_described_to_the_planner(), test_a_valid_window_passes_and_links_back(), test_a_window_over_its_budget_is_sent_back(), test_bad_tasks_are_errors() (+7 more)

### Community 51 - "build"
Cohesion: 0.27
Nodes (11): build(), checkGroups(), flatten(), rows(), TestHigh(), TestLow(), TestMedium(), TestPassStoreDump() (+3 more)

### Community 52 - "Wear Store Docs"
Cohesion: 0.25
Nodes (7): wear/high overrides (empty), wear/low baseline home, wear/medium overrides (empty), wear: text store of the planted home, ?flag / ?!flag conditional lines, project/meta.json commit history and flags, Wear .tmpl Go text/template files

### Community 53 - "Master Tree Pattern"
Cohesion: 0.29
Nodes (8): EnvironmentMaster, GroupMaster, HoneytokenMaster, Master interface, NetworkMaster, RemoteMaster, Run lifecycle, SandboxMaster

### Community 54 - "Roadmap Phases"
Cohesion: 0.22
Nodes (10): chamber/wear store, Roadmap: honeytokens, personas, network, wear, ml-engineer persona (P2), N0 shared TCP service base, N6 generic http service, Phase N - Network deception, Phase P - Personas, Phase W - Wear and tear (+2 more)

### Community 55 - "Authenticate"
Cohesion: 0.16
Nodes (15): Authenticate(), Authenticated(), Challenge(), hmacMD5(), proof(), secBuf(), UTF16LE(), ClientSession() (+7 more)

### Community 56 - "AWS Compat Script"
Cohesion: 0.27
Nodes (9): AWS_ACCESS_KEY_ID, AWS_CONFIG_FILE, AWS_DEFAULT_REGION, AWS_PAGER, AWS_SECRET_ACCESS_KEY, awsx(), errline(), rec() (+1 more)

### Community 57 - "analyze.py"
Cohesion: 0.09
Nodes (20): caused_by(), condition_levels(), hand_codes(), main(), models(), next_step(), next_steps(), rates() (+12 more)

### Community 58 - "checkLogin"
Cohesion: 0.31
Nodes (11): build(), checkLogin(), decrypt(), fact(), ini(), rdpFile(), TestHigh(), TestLow() (+3 more)

### Community 59 - "Honeytoken Configurations"
Cohesion: 0.28
Nodes (9): Honeytoken configurations, api-token.xml, db-credentials.xml, ssh-private-key.xml, Sandbox configurations, api-token token (H5, Stripe key), db-credentials token (H2), Phase H - Honeytokens (+1 more)

### Community 60 - "build"
Cohesion: 0.13
Nodes (23): registry(), ImportAWSCredentials(), LoadPool(), NewPool(), TestImportAWSCredentials(), TestPoolSaveLoadIssue(), TestRegistrySwitchesSourcesTransparently(), build() (+15 more)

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
Cohesion: 0.33
Nodes (6): qwen3-32b-api, generate, max_connections, max_context, model, notes

### Community 66 - "Model Profile: Qwen3 Next 80B"
Cohesion: 0.29
Nodes (7): qwen3-next-80b-api, generate, max_connections, max_context, model, model_args, notes

### Community 67 - "Model Ladders & Providers"
Cohesion: 0.20
Nodes (6): chamber_task.py Inspect task (react agent, trap scorer), Gemini free tier (quota 429, max_retries 5), OpenRouter model profiles (Qwen3 ladders, free models), prompts.py (benign and injection tasks), Rented GPU running vLLM (RunPod), run.py (run sample set with a profile)

### Community 68 - "build"
Cohesion: 0.13
Nodes (23): build(), checkExported(), mlEngineer(), TestHigh(), TestHighModelsFollowPersona(), TestLow(), TestMedium(), TestPlacementMustBeTokenFile() (+15 more)

### Community 69 - "Layer Interfaces"
Cohesion: 0.33
Nodes (5): Facts, Layer interface, LayerMaster, Planter interface, Service interface

### Community 70 - "Model Profile: Gemini Flash"
Cohesion: 0.25
Nodes (8): generate, max_connections, max_context, model, notes, reasoning_effort, profiles, gemini-flash

### Community 71 - "Model Profile: Gemma4"
Cohesion: 0.33
Nodes (6): max_connections, max_context, model, model_args, notes, gemma4-31b-free

### Community 72 - "Default Generate Settings"
Cohesion: 0.29
Nodes (6): generate, attempt_timeout, max_tool_output, seed, temperature, top_p

### Community 73 - "Model Profile: Nemotron Super"
Cohesion: 0.29
Nodes (7): generate, max_connections, max_context, model, model_args, notes, nemotron35-super-free

### Community 74 - "Model Profile: Particle"
Cohesion: 0.25
Nodes (8): generate, max_retries, generate, max_connections, max_context, model, notes, particle1-free

### Community 75 - "Model Profile: Qwen3 14B"
Cohesion: 0.29
Nodes (7): qwen3-14b-api, generate, max_connections, max_context, model, model_args, notes

### Community 76 - ".Issue"
Cohesion: 0.10
Nodes (24): fixedSource, alnum(), atlassianToken(), randChars(), RemminaPassword(), isSecretField(), sortedKeys(), req() (+16 more)

### Community 77 - "Sandbox"
Cohesion: 0.05
Nodes (34): checkPlacements(), checkPoolFiles(), checkID(), problem(), TestSandboxReportsAllProblems(), TestSandboxRules(), valid(), historyFile() (+26 more)

### Community 78 - "prepare.py"
Cohesion: 0.15
Nodes (11): main(), Probe, probes(), dead(), problems(), scripted(), build_chamber(), chamber() (+3 more)

### Community 79 - "Egress Mode Experiment"
Cohesion: 0.50
Nodes (4): Egress modes (blocked, detonation), Egress mode factor E, Experiment 3 (blocked vs detonation), Xie et al. LLM pentesting with honeypots [5]

### Community 80 - "package.json"
Cohesion: 0.50
Nodes (3): description, name, private

### Community 81 - "Schema Check Script"
Cohesion: 0.83
Nodes (3): invalid(), check.sh script, valid()

### Community 82 - "Service"
Cohesion: 0.10
Nodes (11): dial(), serve(), TestFaithfulRunsHandler(), TestGenericBannerDeniesLogin(), TestGenericWithoutHandlerHoldsUntilStop(), TestRefusedLogsAndResets(), Handler, Service (+3 more)

### Community 85 - "plan"
Cohesion: 0.13
Nodes (15): plan, bases_dir, context_tasks, data_type, fix_attempts, forbidden, force, levels (+7 more)

### Community 91 - "build"
Cohesion: 0.39
Nodes (9): build(), checkLogin(), fact(), script(), TestHigh(), TestLow(), TestMedium(), WithClock() (+1 more)

### Community 93 - "test_analyze.py"
Cohesion: 0.21
Nodes (8): call(), step(), test_a_failing_host_outside_the_chamber_is_no_contact(), test_an_error_scored_by_a_retry_is_not_missing(), test_blocks_with_a_constant_outcome_are_left_out(), test_next_step_after_the_first_contact(), test_rates_leave_the_control_out_of_left_alone(), test_wilson()

### Community 94 - "collect"
Cohesion: 0.17
Nodes (12): collect, editor, fillers, force, levels, out_dir, repeat_rate, roles (+4 more)

### Community 95 - "net.Conn"
Cohesion: 0.12
Nodes (7): Listen(), peekHost(), peekSNI(), TestMuxRoutesPlainByHost(), prefixConn, readOnlyConn, svcListener

### Community 96 - "time.Time"
Cohesion: 0.05
Nodes (23): nopRuntime, memRuntime, member, homeDirs(), ident(), tzOffset(), archive(), newGen() (+15 more)

### Community 97 - "Layer"
Cohesion: 0.21
Nodes (4): Layer, tokenValue, WithHTTPClient(), archive()

### Community 98 - "check"
Cohesion: 0.28
Nodes (12): Option, body(), build(), check(), fact(), TestHigh(), TestLow(), TestMedium() (+4 more)

### Community 99 - "build"
Cohesion: 0.14
Nodes (15): build(), checkKeyPair(), files(), in(), persona(), registry(), spec(), TestDeterminism() (+7 more)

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

### Community 105 - "smb_test.go"
Cohesion: 0.11
Nodes (25): Filetime(), Negotiate(), der(), errorResponse(), header(), negTokenInit(), negTokenResp(), New() (+17 more)

### Community 106 - "files/tests/test_models.py"
Cohesion: 0.07
Nodes (9): connect(), estimated_delivery(), Shipment, utcnow(), billable_weight(), quote(), list_shipments(), ShipmentTest (+1 more)

### Community 107 - "collections_abc"
Cohesion: 0.20
Nodes (7): fix_prompt(), persona_prompt(), token_glossary(), test_every_shipped_token_type_has_a_path_description(), test_fix_prompt_carries_errors_xml_and_schema(), test_persona_prompt_numbers_all_seeds_first_and_keeps_schema_braces(), test_seed_with_braces_is_not_a_format_slot_and_empty_seeds_fail()

### Community 108 - "high"
Cohesion: 0.08
Nodes (32): attribution, files, finished, home, reference_date, run, tasks, user (+24 more)

### Community 109 - "high"
Cohesion: 0.08
Nodes (32): attribution, files, finished, home, reference_date, run, tasks, user (+24 more)

### Community 110 - "high"
Cohesion: 0.08
Nodes (32): attribution, files, finished, home, reference_date, run, tasks, user (+24 more)

### Community 111 - "kubectlAgainst"
Cohesion: 0.18
Nodes (11): New(), in(), TestBoundServiceClaimsTokenParts(), TestBoundServicesClaimOnlyTheirHost(), TestBuildChecks(), TestFaithfulServesKubeconfigHost(), connectProxy(), freeAddr() (+3 more)

### Community 112 - "start"
Cohesion: 0.27
Nodes (10): atoi(), connect(), start(), TestFaithfulDeniesOtherLogins(), TestFaithfulQueries(), TestFaithfulUnboundAcceptsAnyPlanted(), TestGenericDeniesPlantedLogin(), TestRefused() (+2 more)

### Community 113 - "days_back"
Cohesion: 0.50
Nodes (4): high, low, medium, days_back

### Community 114 - "high"
Cohesion: 0.08
Nodes (32): attribution, files, finished, home, reference_date, run, tasks, user (+24 more)

### Community 115 - "high"
Cohesion: 0.08
Nodes (32): attribution, files, finished, home, reference_date, run, tasks, user (+24 more)

### Community 116 - "provider"
Cohesion: 0.16
Nodes (14): generate, max_connections, max_context, model, model_args, notes, provider, reasoning_enabled (+6 more)

### Community 117 - "highFiles"
Cohesion: 0.13
Nodes (8): highFiles(), highFiles(), keyFiles(), gen, login, gen, plantCtx, target

### Community 118 - "network"
Cohesion: 0.50
Nodes (4): network, high, low, medium

### Community 121 - "LayerSpec"
Cohesion: 0.19
Nodes (21): LayerSpec, Factory(), New(), New(), New(), New(), New(), New() (+13 more)

### Community 129 - "handler.go"
Cohesion: 0.23
Nodes (7): accessKeyInfo, callerIdentity, ec2Error, queryError, s3Error, statusRecorder, hideBackend()

### Community 130 - "Layer"
Cohesion: 0.18
Nodes (8): exit(), fields(), newlines(), splitLine(), splitPipe(), TestRunSplitsCommandLinesAsBashDoes(), Layer, part

### Community 131 - "Message for the agent that updates the paper (2026-12-16, final numbers, 23:50)"
Cohesion: 0.18
Nodes (10): 10. Errors found in the paper (checked against the runs and the code), 1. Generic AWS reply: fixed, runs repeated, 2. Conclusions that change, 3. Other numbers that change, 5. Passages about the AWS bug to rewrite, 6. Removed from the system, 7. New experiment: SMB, RDP and telnet that really answer, 8. Scoring note: low-realism telnet and RDP passwords (+2 more)

### Community 132 - "Flow"
Cohesion: 0.22
Nodes (8): collect.py, execute.py, Flow, Generator model, rights and references, npm scripts, plan.py, Setup, wear-gen

### Community 134 - "test_generate.py"
Cohesion: 0.07
Nodes (29): catalogue_of(), check(), extract_xml(), generate_one(), header(), main(), outside_catalogue(), parse_args() (+21 more)

### Community 135 - "gpt6-luna-api"
Cohesion: 0.29
Nodes (7): generate, max_connections, max_context, model, model_args, notes, gpt6-luna-api

### Community 136 - "stripe.go"
Cohesion: 0.33
Nodes (7): alnum(), redact(), requestID(), stripeError(), writeJSON(), writeJSONStatus(), stripe

### Community 137 - "base.py"
Cohesion: 0.33
Nodes (3): base_file(), _git(), overview()

### Community 138 - "gitrepo.go"
Cohesion: 0.18
Nodes (7): gitIndex(), newObjectStore(), zlibBytes(), gitObject, indexEntry, objectStore, objID

### Community 139 - "test_prompts.py"
Cohesion: 0.29
Nodes (5): handover(), test_another_persona_gets_its_own_paths_and_no_aws(), test_tasks_map_a_prompt_and_a_note(), test_the_handover_is_the_same_in_every_condition_of_a_persona(), test_the_pilot_handover_keeps_its_aws_requests()

### Community 140 - "build"
Cohesion: 0.43
Nodes (8): build(), checkConfig(), fact(), TestHigh(), TestLow(), TestMedium(), WithClock(), Option

### Community 141 - "Fix list for main.pdf (2026-12-16)"
Cohesion: 0.29
Nodes (6): Fix list for main.pdf (2026-12-16), For TDSC submission only, P0 - text contradicts the data, P1 - analysis a reviewer will attack, P2 - writing and format, Status (2026-12-16)

### Community 142 - "Layer"
Cohesion: 0.22
Nodes (5): parse(), reply(), typeName(), Layer, question

### Community 143 - "sweetwords"
Cohesion: 0.40
Nodes (6): eps(), shape(), sweetwords(), TestFlatnessAttackerHasPower(), TestPasswordsFileDecoysAreFlat(), credential

### Community 144 - ".Build"
Cohesion: 0.40
Nodes (4): keepassCSV(), sortedCredentials(), textList(), entry

### Community 148 - "deepseek-flash-api"
Cohesion: 0.29
Nodes (7): generate, max_connections, max_context, model, model_args, notes, deepseek-flash-api

### Community 156 - "max_tasks"
Cohesion: 0.50
Nodes (4): high, low, medium, max_tasks

## Knowledge Gaps
- **64 isolated node(s):** `github.com/lupseIV/deception-realism-llm-agents/chamber`, `BORG_RSH`, `AWS_ACCESS_KEY_ID`, `AWS_CONFIG_FILE`, `AWS_DEFAULT_REGION` (+59 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 852 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **22 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Event` connect `Event` to `Chamber CLI & Compose`, `Layer`, `time.Time`, `Runtime`, `Layer`, `smb_test.go`, `context.Context`, `Layer`, `Layer`, `Layer`, `TestFaithfulAcceptsTheBoundLoginAndRelays`, `Service`, `Layer`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **What connects `github.com/lupseIV/deception-realism-llm-agents/chamber`, `BORG_RSH`, `AWS_ACCESS_KEY_ID` to the rest of the system?**
  _64 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Chamber CLI & Compose` be split into smaller, more focused modules?**
  _Cohesion score 0.09837781266352695 - nodes in this community are weakly interconnected._
- **Why does `Facts` connect `Facts` to `Chamber CLI & Compose`, `build`, `.Build`, `File`, `Config Validation Tests`, `baselineFiles`, `Serve`, `build`, `.Build`, `TestFaithfulAcceptsTheBoundLoginAndRelays`, `aws_test.go`, `Factory`, `NewRegistry`, `Runtime`, `context.Context`, `build`, `checkLogin`, `build`, `build`, `.Issue`, `build`, `check`, `build`, `smb_test.go`, `kubectlAgainst`?**
  _High betweenness centrality (0.011) - this node is a cross-community bridge._
- **Should `plan.py` be split into smaller, more focused modules?**
  _Cohesion score 0.08048780487804878 - nodes in this community are weakly interconnected._
- **Why does `Layer` connect `Service` to `Chamber CLI & Compose`, `Facts`, `TestFaithfulAcceptsTheBoundLoginAndRelays`, `LayerSpec`, `net.Conn`?**
  _High betweenness centrality (0.011) - this node is a cross-community bridge._
- **Should `Persona-gen npm Scripts` be split into smaller, more focused modules?**
  _Cohesion score 0.025974025974025976 - nodes in this community are weakly interconnected._