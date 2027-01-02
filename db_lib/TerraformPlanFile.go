package db_lib

import (
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/semaphoreui/semaphore/db"
)

// terraformArg is one option or positional argument of a terraform command
// line, together with the tokens it was written with.
type terraformArg struct {
	name   string // name of the option without dashes, empty for a positional argument
	value  string
	tokens []string
}

// parseTerraformArgs groups the tokens of a command line the way the flag
// parser of Terraform does: "-var a=1" is one option written with two tokens,
// and "-var=a=1" is the same option written with one.
func parseTerraformArgs(args []string) (res []terraformArg) {
	for i := 0; i < len(args); i++ {
		token := args[i]

		// The separator is dropped, because more options are added at the end.
		if token == "--" {
			continue
		}

		if len(token) < 2 || token[0] != '-' {
			res = append(res, terraformArg{value: token, tokens: []string{token}})
			continue
		}

		name, value, hasValue := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(token, "-"), "-"), "=")
		arg := terraformArg{name: name, value: value, tokens: []string{token}}

		if !hasValue && i+1 < len(args) && terraformOptionTakesNext(name, args[i+1]) {
			i++
			arg.value = args[i]
			arg.tokens = append(arg.tokens, args[i])
		}

		res = append(res, arg)
	}
	return
}

func terraformOptionTakesNext(name string, next string) bool {
	switch name {
	case "var", "var-file", "target", "target-file", "exclude", "exclude-file", "replace", "invoke",
		"out", "generate-config-out", "parallelism", "lock-timeout", "state", "state-out", "backup":
		return true
	case "auto-approve", "destroy", "refresh", "refresh-only", "compact-warnings", "no-color", "json",
		"input", "lock", "detailed-exitcode", "concise", "show-sensitive", "allow-deferral",
		"non-interactive":
		return false
	default:
		// An option this list does not know, such as one of Terragrunt.
		return !strings.HasPrefix(next, "-")
	}
}

// isPlanningOption tells whether the option changes what is planned.
func (a terraformArg) isPlanningOption() bool {
	switch a.name {
	case "var", "var-file", "target", "target-file", "exclude", "exclude-file", "replace", "invoke",
		"destroy", "refresh", "refresh-only", "allow-deferral", "state":
		return true
	}
	return false
}

func (a terraformArg) isVariable() bool {
	return a.name == "var" || a.name == "var-file"
}

func (a terraformArg) isCollectionVariable() bool {
	_, value, _ := strings.Cut(a.value, "=")
	value = strings.TrimSpace(value)
	return a.name == "var" && (strings.HasPrefix(value, "[") || strings.HasPrefix(value, "{"))
}

// isPlanOnlyOption tells whether only the plan command knows the option.
func (a terraformArg) isPlanOnlyOption() bool {
	switch a.name {
	case "out", "generate-config-out", "detailed-exitcode":
		return true
	}
	return false
}

// terraformPlanOut returns the file the arguments save the plan to, if any.
func terraformPlanOut(planArgs []string) (out string) {
	for _, arg := range parseTerraformArgs(planArgs) {
		if arg.name == "out" {
			out = arg.value
		}
	}
	return
}

// withoutPlanOut removes the plan file chosen by the template. Parallel tasks
// share the directory of the template, so another task could replace that file
// while this one waits for a confirmation.
func withoutPlanOut(planArgs []string) (res []string) {
	for _, arg := range parseTerraformArgs(planArgs) {
		if arg.name != "out" {
			res = append(res, arg.tokens...)
		}
	}
	return
}

// withoutPositionalArgs removes the name of the plan file from the arguments of
// the apply stage. No such file is made if apply has to plan again, and an old
// one could still be in the directory.
func withoutPositionalArgs(args []string) (res []string) {
	for _, arg := range parseTerraformArgs(args) {
		if arg.name != "" {
			res = append(res, arg.tokens...)
		}
	}
	return
}

// appliesOwnPlanFile tells whether the arguments of the apply stage name a plan
// file other than the one the plan stage saves to planOut.
func appliesOwnPlanFile(applyArgs []string, planOut string) bool {
	for _, arg := range parseTerraformArgs(applyArgs) {
		if arg.name == "" && (planOut == "" || path.Clean(arg.value) != path.Clean(planOut)) {
			return true
		}
	}
	return false
}

// mergePlanningOptions adds the planning options which are set only for the
// apply stage to the plan stage. The saved plan is applied as is, so an option
// such as -target must already be in effect when the plan is made and shown.
// The options of the apply stage come last and in their own order, because the
// last value of a variable wins.
func mergePlanningOptions(planArgs []string, applyArgs []string) (res []string) {
	applied := make(map[string]bool)
	var applyOptions []string
	for _, arg := range parseTerraformArgs(applyArgs) {
		if arg.isPlanningOption() {
			applied[arg.name+"="+arg.value] = true
			applyOptions = append(applyOptions, arg.tokens...)
		}
	}

	var planOptions []string
	for _, arg := range parseTerraformArgs(planArgs) {
		if arg.isPlanningOption() {
			planOptions = append(planOptions, arg.tokens...)
		}
		if !applied[arg.name+"="+arg.value] {
			res = append(res, arg.tokens...)
		}
	}

	if slices.Equal(planOptions, applyOptions) {
		return planArgs
	}
	return append(res, applyOptions...)
}

// savedPlanApplyArgs builds the arguments which apply planFile: the options of
// the apply stage without those that belong to planning, and the file itself.
// The variables the plan was made with are repeated as far as the Terraform
// which printed versionOutput accepts them.
func savedPlanApplyArgs(planArgs []string, applyArgs []string, planFile string, versionOutput string) (res []string) {
	for _, arg := range parseTerraformArgs(applyArgs) {
		if arg.name != "" && !arg.isPlanningOption() && !arg.isPlanOnlyOption() {
			res = append(res, arg.tokens...)
		}
	}

	withVariables := acceptsVariablesWithPlan(versionOutput)
	// Terraform 1.10.0 takes a list or an object given with -var for a value
	// other than the same one in the plan.
	skipCollections := strings.Contains(versionOutput, "Terraform v1.10.0\n")

	for _, arg := range parseTerraformArgs(planArgs) {
		switch {
		case arg.name == "state":
			// A plan does not store which state file it was made for.
			res = append(res, arg.tokens...)
		case arg.isVariable() && withVariables && (!skipCollections || !arg.isCollectionVariable()):
			res = append(res, arg.tokens...)
		}
	}

	// Terragrunt recognizes a plan file only as the last argument.
	return append(res, planFile)
}

func hasTerraformVariables(args []string) bool {
	for _, arg := range parseTerraformArgs(args) {
		if arg.isVariable() {
			return true
		}
	}
	return false
}

// acceptsVariablesWithPlan reads the output of the version command and tells
// whether variables may be passed together with a saved plan. Terraform before
// 1.10 and OpenTofu before 1.11 refuse them. Later versions compare them with
// the plan, and need them for ephemeral variables, which a plan does not store.
func acceptsVariablesWithPlan(versionOutput string) bool {
	match := regexp.MustCompile(`(Terraform|OpenTofu) v(\d+)\.(\d+)`).FindStringSubmatch(versionOutput)
	if match == nil {
		return false
	}

	major, _ := strconv.Atoi(match[2])
	minor, _ := strconv.Atoi(match[3])

	minMinor := 10
	if match[1] == "OpenTofu" {
		minMinor = 11
	}
	return major > 1 || major == 1 && minor >= minMinor
}

// runsManyTerragruntUnits tells whether Terragrunt is asked to run a command in
// several units at once. One plan file cannot hold their plans, and a plan of a
// unit made before its dependencies are applied may contain their mock outputs.
func runsManyTerragruntUnits(app string, args []string, environmentVars []string) bool {
	if app != string(db.AppTerragrunt) {
		return false
	}

	for _, arg := range parseTerraformArgs(args) {
		switch arg.name {
		case "all", "a", "graph":
			if arg.value != "false" {
				return true
			}
		case "":
			if arg.value == "run-all" {
				return true
			}
		}
	}

	for _, name := range []string{"TG_ALL", "TG_GRAPH"} {
		if enabled, err := strconv.ParseBool(effectiveEnvironmentVar(name, environmentVars)); err == nil && enabled {
			return true
		}
	}

	return false
}

// filterCLIArgs returns the options of a TF_CLI_ARGS value which keep accepts,
// quoted the way they were.
func filterCLIArgs(value string, keep func(arg terraformArg) bool) string {
	raw := regexp.MustCompile(`("[^"]*"|'[^']*'|\\.|[^\s"'\\])+`).FindAllString(value, -1)

	unquote := strings.NewReplacer(`"`, "", `'`, "")
	tokens := make([]string, len(raw))
	for i := range raw {
		tokens[i] = unquote.Replace(raw[i])
	}

	var res []string
	for _, arg := range parseTerraformArgs(tokens) {
		if keep(arg) {
			res = append(res, raw[:len(arg.tokens)]...)
		}
		raw = raw[len(arg.tokens):]
	}
	return strings.Join(res, " ")
}

// planningOptionsFromApplyEnv returns the TF_CLI_ARGS_plan variable extended
// with the planning options of TF_CLI_ARGS_apply, for the same reason as
// mergePlanningOptions. It returns nothing if there are no such options.
func planningOptionsFromApplyEnv(environmentVars []string) []string {
	options := filterCLIArgs(effectiveEnvironmentVar("TF_CLI_ARGS_apply", environmentVars), terraformArg.isPlanningOption)
	if options == "" {
		return nil
	}
	planOptions := effectiveEnvironmentVar("TF_CLI_ARGS_plan", environmentVars)
	return []string{"TF_CLI_ARGS_plan=" + strings.TrimSpace(planOptions+" "+options)}
}

// variablesInCLIArgsEnv returns the TF_CLI_ARGS variables which carry -var or
// -var-file to the apply command, with these options removed.
func variablesInCLIArgsEnv(environmentVars []string) (res []string) {
	for _, name := range []string{"TF_CLI_ARGS", "TF_CLI_ARGS_apply"} {
		value := effectiveEnvironmentVar(name, environmentVars)
		if filterCLIArgs(value, terraformArg.isVariable) != "" {
			rest := filterCLIArgs(value, func(arg terraformArg) bool { return !arg.isVariable() })
			res = append(res, name+"="+rest)
		}
	}
	return
}

// effectiveEnvironmentVar returns the value a command started with
// environmentVars on top of the base environment sees.
func effectiveEnvironmentVar(name string, environmentVars []string) string {
	value := BaseEnvironmentVar(name)
	for _, env := range environmentVars {
		if v, ok := strings.CutPrefix(env, name+"="); ok {
			value = v
		}
	}
	return value
}
