package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"project-zero-dawn/runtime/events"
)

type appConfig struct {
	task           string
	mode           string
	model          string
	apiKey         string
	codexCmd       string
	adapterCmd     string
	timeoutSec     int
	eventHookCmd   string
	eventHooksFile string

	repoRoot      string
	promptsDir    string
	runsDir       string
	memoryLogPath string
	systemPrompts map[string]string
}

var allowedModes = map[string]bool{
	"api":       true,
	"mock":      true,
	"codex-cli": true,
}

func main() {
	cfg, err := parseConfig()
	if err != nil {
		exitErr(err)
	}

	if err := run(cfg); err != nil {
		exitErr(err)
	}
}

func run(cfg appConfig) error {
	runDir, err := createUniqueRunDir(cfg.runsDir)
	if err != nil {
		return err
	}
	relRunDir, _ := filepath.Rel(cfg.repoRoot, runDir)
	bus, err := initEventBus(cfg)
	if err != nil {
		return err
	}
	emitEvent(bus, events.EventRunStarted, map[string]string{
		"mode":    cfg.mode,
		"task":    cfg.task,
		"run_dir": relRunDir,
	})

	if err := writeText(filepath.Join(runDir, "00-task.md"), cfg.task); err != nil {
		return err
	}

	planUser := buildUserPrompts(cfg.task, "", "", "")["gaia_plan"]
	plan, err := runStep(cfg, "gaia_plan", planUser, mockGaiaPlan(cfg.task))
	if err != nil {
		return fmt.Errorf("gaia plan step failed: %w", err)
	}
	if err := writeText(filepath.Join(runDir, "10-gaia-plan.md"), plan); err != nil {
		return err
	}
	emitEvent(bus, events.EventPlanWritten, map[string]string{
		"run_dir": relRunDir,
		"packet":  "10-gaia-plan.md",
	})

	buildUser := buildUserPrompts(cfg.task, plan, "", "")["hephaestus_build"]
	build, err := runStep(cfg, "hephaestus_build", buildUser, mockHephaestusBuild())
	if err != nil {
		return fmt.Errorf("hephaestus build step failed: %w", err)
	}
	if err := writeText(filepath.Join(runDir, "20-hephaestus-build.md"), build); err != nil {
		return err
	}
	emitEvent(bus, events.EventBuildWritten, map[string]string{
		"run_dir": relRunDir,
		"packet":  "20-hephaestus-build.md",
	})

	riskUser := buildUserPrompts(cfg.task, plan, build, "")["hades_risk"]
	risk, err := runStep(cfg, "hades_risk", riskUser, mockHadesRisk())
	if err != nil {
		return fmt.Errorf("hades risk step failed: %w", err)
	}
	if err := writeText(filepath.Join(runDir, "30-hades-risk.md"), risk); err != nil {
		return err
	}
	emitEvent(bus, events.EventRiskWritten, map[string]string{
		"run_dir": relRunDir,
		"packet":  "30-hades-risk.md",
	})

	decisionUser := buildUserPrompts(cfg.task, plan, build, risk)["gaia_decision"]
	decision, err := runStep(cfg, "gaia_decision", decisionUser, mockGaiaDecision())
	if err != nil {
		return fmt.Errorf("gaia decision step failed: %w", err)
	}
	if err := writeText(filepath.Join(runDir, "40-gaia-decision.md"), decision); err != nil {
		return err
	}
	emitEvent(bus, events.EventDecisionWritten, map[string]string{
		"run_dir": relRunDir,
		"packet":  "40-gaia-decision.md",
	})

	if err := appendMemoryEntry(cfg, runDir, cfg.task, decision); err != nil {
		return err
	}
	emitEvent(bus, events.EventRunCompleted, map[string]string{
		"run_dir":  relRunDir,
		"decision": extractDecision(decision),
	})

	fmt.Printf("Mode: %s\n", cfg.mode)
	fmt.Printf("Run directory: %s\n", relRunDir)
	fmt.Println("Generated packets:")
	fmt.Println("  - 10-gaia-plan.md")
	fmt.Println("  - 20-hephaestus-build.md")
	fmt.Println("  - 30-hades-risk.md")
	fmt.Println("  - 40-gaia-decision.md")
	fmt.Println("Updated durable memory log: prompts/memory-log.md")
	return nil
}

func createUniqueRunDir(runsDir string) (string, error) {
	if err := os.MkdirAll(runsDir, 0o755); err != nil {
		return "", fmt.Errorf("ensure runs directory: %w", err)
	}

	base := nowStamp()
	for i := 0; i < 1000; i++ {
		name := base
		if i > 0 {
			name = fmt.Sprintf("%s-%02d", base, i)
		}
		path := filepath.Join(runsDir, name)
		err := os.Mkdir(path, 0o755)
		if err == nil {
			return path, nil
		}
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return "", fmt.Errorf("create run directory: %w", err)
	}
	return "", errors.New("could not allocate unique run directory")
}

func parseConfig() (appConfig, error) {
	modelDefault := strings.TrimSpace(os.Getenv("PZD_MODEL"))
	if modelDefault == "" {
		modelDefault = "gpt-5"
	}

	var cfg appConfig
	flag.StringVar(&cfg.task, "task", "", "User objective for this run.")
	flag.StringVar(&cfg.mode, "mode", "api", "api | mock | codex-cli")
	flag.StringVar(&cfg.model, "model", modelDefault, "Model for api/codex-cli modes.")
	flag.StringVar(
		&cfg.codexCmd,
		"codex-cmd",
		strings.TrimSpace(os.Getenv("PZD_CODEX_CLI_COMMAND")),
		"Command used in codex-cli mode (reads prompt from stdin, prints text).",
	)
	flag.StringVar(
		&cfg.adapterCmd,
		"adapter-cmd",
		strings.TrimSpace(os.Getenv("PZD_CODEX_ADAPTER_CMD")),
		"Optional adapter command for codex-cli mode (reads JSON on stdin, prints text).",
	)
	flag.StringVar(
		&cfg.eventHookCmd,
		"event-hook-cmd",
		strings.TrimSpace(os.Getenv("PZD_EVENT_HOOK_CMD")),
		"Optional command hook for all events (receives event JSON on stdin).",
	)
	flag.StringVar(
		&cfg.eventHooksFile,
		"event-hooks-file",
		strings.TrimSpace(os.Getenv("PZD_EVENT_HOOKS_FILE")),
		"Optional JSON config file for event hooks.",
	)
	flag.Parse()

	cfg.task = strings.TrimSpace(cfg.task)
	cfg.mode = strings.TrimSpace(cfg.mode)
	cfg.model = strings.TrimSpace(cfg.model)
	cfg.apiKey = strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	cfg.timeoutSec = envInt("PZD_CODEX_CLI_TIMEOUT_SECONDS", 600)
	if cfg.timeoutSec < 1 {
		cfg.timeoutSec = 600
	}

	if cfg.task == "" {
		return cfg, errors.New("task cannot be empty")
	}
	if !allowedModes[cfg.mode] {
		return cfg, fmt.Errorf("invalid mode %q (use: api | mock | codex-cli)", cfg.mode)
	}
	if cfg.mode == "api" && cfg.apiKey == "" {
		return cfg, errors.New(
			"OPENAI_API_KEY is required for --mode api. Use --mode codex-cli for local host auth or --mode mock for offline demo",
		)
	}
	if cfg.mode == "codex-cli" && cfg.codexCmd == "" && cfg.adapterCmd == "" {
		return cfg, errors.New(
			"codex-cli mode requires either --codex-cmd/PZD_CODEX_CLI_COMMAND or --adapter-cmd/PZD_CODEX_ADAPTER_CMD",
		)
	}

	repoRoot, err := findRepoRoot()
	if err != nil {
		return cfg, err
	}
	cfg.repoRoot = repoRoot
	cfg.promptsDir = filepath.Join(repoRoot, "prompts")
	cfg.runsDir = filepath.Join(cfg.promptsDir, "runs")
	cfg.memoryLogPath = filepath.Join(cfg.promptsDir, "memory-log.md")
	cfg.systemPrompts = map[string]string{
		"gaia_plan":        filepath.Join(cfg.promptsDir, "gaia-plan-system.md"),
		"hephaestus_build": filepath.Join(cfg.promptsDir, "hephaestus-build-system.md"),
		"hades_risk":       filepath.Join(cfg.promptsDir, "hades-risk-system.md"),
		"gaia_decision":    filepath.Join(cfg.promptsDir, "gaia-decision-system.md"),
	}
	return cfg, nil
}

func initEventBus(cfg appConfig) (*events.Bus, error) {
	bus := events.NewBus()

	if cfg.eventHookCmd != "" {
		hook := events.CommandHook{
			Name:       "env-all-events",
			EventType:  events.AnyEvent,
			Command:    cfg.eventHookCmd,
			WorkingDir: cfg.repoRoot,
		}
		if err := hook.Register(bus); err != nil {
			return nil, fmt.Errorf("register event-hook-cmd: %w", err)
		}
	}

	if cfg.eventHooksFile != "" {
		cfgPath := cfg.eventHooksFile
		if !filepath.IsAbs(cfgPath) {
			cfgPath = filepath.Join(cfg.repoRoot, cfgPath)
		}
		hookCfg, err := events.LoadHookConfig(cfgPath)
		if err != nil {
			return nil, fmt.Errorf("load event hooks file: %w", err)
		}
		if err := events.RegisterConfiguredHooks(bus, hookCfg, cfg.repoRoot); err != nil {
			return nil, fmt.Errorf("register event hooks: %w", err)
		}
	}

	return bus, nil
}

func emitEvent(bus *events.Bus, eventType events.EventType, payload map[string]string) {
	if bus == nil {
		return
	}

	report := bus.Publish(context.Background(), events.Event{
		Type:    eventType,
		Source:  "pzd-runner",
		Payload: payload,
	})
	if !report.HasErrors() {
		return
	}
	for _, result := range report.HandlerResults {
		if result.Error == "" {
			continue
		}
		fmt.Fprintf(os.Stderr, "warning: event hook %q failed for %s: %s\n", result.Name, eventType, result.Error)
	}
}

func findRepoRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("resolve cwd: %w", err)
	}

	cur := wd
	for {
		agentPath := filepath.Join(cur, "AGENTS.md")
		if _, err := os.Stat(agentPath); err == nil {
			return cur, nil
		}

		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}

	return "", errors.New("could not locate repo root containing AGENTS.md")
}

func runStep(cfg appConfig, promptKey, userPrompt, mockText string) (string, error) {
	if cfg.mode == "mock" {
		return mockText, nil
	}

	systemPrompt, err := readText(cfg.systemPrompts[promptKey])
	if err != nil {
		return "", err
	}

	if cfg.mode == "api" {
		return callOpenAI(cfg.model, systemPrompt, userPrompt, cfg.apiKey)
	}
	return callCodexCLI(cfg, systemPrompt, userPrompt)
}

func callOpenAI(model, systemPrompt, userPrompt, apiKey string) (string, error) {
	endpoint := strings.TrimSpace(os.Getenv("OPENAI_RESPONSES_URL"))
	if endpoint == "" {
		endpoint = "https://api.openai.com/v1/responses"
	}

	payload := map[string]any{
		"model": model,
		"input": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("openai request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("openai api error: %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
	}

	var decoded map[string]any
	if err := json.Unmarshal(respBody, &decoded); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	return extractTextFromResponse(decoded)
}

func extractTextFromResponse(payload map[string]any) (string, error) {
	if raw, ok := payload["output_text"].(string); ok && strings.TrimSpace(raw) != "" {
		return strings.TrimSpace(raw), nil
	}

	outputItems, ok := payload["output"].([]any)
	if !ok {
		return "", errors.New("responses api returned no text output")
	}

	var fragments []string
	for _, item := range outputItems {
		itemMap, ok := item.(map[string]any)
		if !ok {
			continue
		}
		contentItems, ok := itemMap["content"].([]any)
		if !ok {
			continue
		}
		for _, content := range contentItems {
			contentMap, ok := content.(map[string]any)
			if !ok {
				continue
			}
			text, ok := contentMap["text"].(string)
			if ok && strings.TrimSpace(text) != "" {
				fragments = append(fragments, strings.TrimSpace(text))
			}
		}
	}
	if len(fragments) == 0 {
		return "", errors.New("responses api returned no text output")
	}
	return strings.Join(fragments, "\n"), nil
}

func callCodexCLI(cfg appConfig, systemPrompt, userPrompt string) (string, error) {
	if cfg.adapterCmd != "" {
		payload := map[string]string{
			"model":         cfg.model,
			"system_prompt": systemPrompt,
			"user_prompt":   userPrompt,
		}
		body, err := json.Marshal(payload)
		if err != nil {
			return "", fmt.Errorf("marshal adapter payload: %w", err)
		}
		return runCommandForText(cfg.adapterCmd, string(body), cfg.timeoutSec)
	}

	prompt := buildCodexPrompt(systemPrompt, userPrompt)
	return runCommandForText(cfg.codexCmd, prompt, cfg.timeoutSec)
}

func runCommandForText(command, stdin string, timeoutSec int) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "bash", "-lc", command)
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return "", fmt.Errorf("command timed out after %ds", timeoutSec)
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("command failed: %s", msg)
	}

	return extractTextFromCommandOutput(stdout.String())
}

func buildCodexPrompt(systemPrompt, userPrompt string) string {
	return strings.TrimSpace(strings.Join(
		[]string{
			"System Instructions:",
			strings.TrimSpace(systemPrompt),
			"",
			"User Request:",
			strings.TrimSpace(userPrompt),
			"",
			"Return only the final response text.",
		},
		"\n",
	))
}

func extractTextFromCommandOutput(stdout string) (string, error) {
	text := strings.TrimSpace(stdout)
	if text == "" {
		return "", errors.New("command returned empty output")
	}

	var payload map[string]any
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		return text, nil
	}

	if out, ok := payload["output_text"].(string); ok && strings.TrimSpace(out) != "" {
		return strings.TrimSpace(out), nil
	}
	if out, ok := payload["text"].(string); ok && strings.TrimSpace(out) != "" {
		return strings.TrimSpace(out), nil
	}
	return text, nil
}

func buildUserPrompts(task, plan, build, risk string) map[string]string {
	return map[string]string{
		"gaia_plan": "User Request:\n" +
			task +
			"\n\nReturn the Plan Packet only.",
		"hephaestus_build": "Task:\n" +
			task +
			"\n\nGAIA Plan Packet:\n" +
			plan +
			"\n\nReturn the Build Packet only.",
		"hades_risk": "Task:\n" +
			task +
			"\n\nGAIA Plan Packet:\n" +
			plan +
			"\n\nHEPHAESTUS Build Packet:\n" +
			build +
			"\n\nReturn the Risk Packet only.",
		"gaia_decision": "Task:\n" +
			task +
			"\n\nGAIA Plan Packet:\n" +
			plan +
			"\n\nHEPHAESTUS Build Packet:\n" +
			build +
			"\n\nHADES Risk Packet:\n" +
			risk +
			"\n\nReturn the Decision Packet only.",
	}
}

func appendMemoryEntry(cfg appConfig, runDir, task, decisionPacket string) error {
	decision := extractDecision(decisionPacket)
	relRunDir, _ := filepath.Rel(cfg.repoRoot, runDir)
	entry := strings.Join(
		[]string{
			"",
			"## " + time.Now().UTC().Format("2006-01-02 15:04:05Z"),
			"- Task: " + task,
			"- Decision: " + decision,
			"- Run Artifacts: " + relRunDir,
			"- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.",
			"",
		},
		"\n",
	)
	return appendText(cfg.memoryLogPath, entry)
}

func extractDecision(packet string) string {
	re := regexp.MustCompile(`(?m)^- Decision:\s*(.+)$`)
	matches := re.FindStringSubmatch(packet)
	if len(matches) < 2 {
		return "Unknown"
	}
	return strings.TrimSpace(matches[1])
}

func readText(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	return strings.TrimSpace(string(content)), nil
}

func writeText(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("ensure directory for %s: %w", path, err)
	}
	if err := os.WriteFile(path, []byte(strings.TrimRight(text, "\n")+"\n"), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func appendText(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("ensure directory for %s: %w", path, err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()
	if _, err := f.WriteString(text); err != nil {
		return fmt.Errorf("append %s: %w", path, err)
	}
	return nil
}

func envInt(name string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}

func nowStamp() string {
	return time.Now().UTC().Format("20060102-150405Z")
}

func exitErr(err error) {
	fmt.Fprintf(os.Stderr, "error: %s\n", err)
	os.Exit(1)
}

func mockGaiaPlan(task string) string {
	return strings.Join(
		[]string{
			"- Objective: Deliver the requested outcome: " + task,
			"- Scope In: Create a minimal runnable workflow and durable prompt/memory process.",
			"- Scope Out: Hosted queues, TTS, and nonessential integrations.",
			"- Constraints: Keep changes local, explicit, and testable from the repo.",
			"- Acceptance Tests:",
			"  - A command runs the 4-stage packet cycle.",
			"  - Run artifacts are saved under prompts/runs/<timestamp>/.",
			"  - AGENTS.md requires durable prompt-based memory.",
			"- Risk Watchlist:",
			"  - API credential handling.",
			"  - Drift between plan and implementation.",
			"  - Missing verification evidence.",
		},
		"\n",
	)
}

func mockHephaestusBuild() string {
	return strings.Join(
		[]string{
			"- Files Changed:",
			"  - AGENTS.md",
			"  - README.md",
			"  - prompts/*",
			"  - cmd/pzd-runner/main.go",
			"- Implementation Notes:",
			"  - Added role-specific prompt files and durable memory log.",
			"  - Added a CLI orchestrator with real and mock execution modes.",
			"  - Saved packet outputs per run in prompts/runs/.",
			"- Verification Commands:",
			"  - make demo",
			"- Verification Results:",
			"  - Command completed and produced all packet files.",
			"- Limitations:",
			"  - Mock mode does not validate model quality.",
		},
		"\n",
	)
}

func mockHadesRisk() string {
	return strings.Join(
		[]string{
			"- Gate: PASS-WITH-CONDITIONS",
			"- Critical Findings:",
			"  - None.",
			"- High Findings:",
			"  - Real API mode depends on valid OPENAI_API_KEY and reachable endpoint.",
			"- Medium Findings:",
			"  - Prompt quality may need iterative hardening for production tasks.",
			"- Required Mitigations:",
			"  - Add CI smoke test for --mock mode.",
			"  - Add response schema checks for stricter packet format validation.",
			"- Residual Risk:",
			"  - Output quality remains model-dependent.",
		},
		"\n",
	)
}

func mockGaiaDecision() string {
	return strings.Join(
		[]string{
			"- Decision: Ship",
			"- Reasoning:",
			"  - Core acceptance criteria are met for a local runnable demo.",
			"- Follow-ups:",
			"  - Add CI smoke test.",
			"  - Expand prompts with project-specific safeguards.",
			"- Owners/Deadlines:",
			"  - HEPHAESTUS / next iteration.",
			"  - HADES / next review cycle.",
		},
		"\n",
	)
}
