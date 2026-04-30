// Package cmd defines all CLI commands for the Riverside CLI.
package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/riverside-cli/riverside/internal/client"
	"github.com/riverside-cli/riverside/internal/config"
	"github.com/riverside-cli/riverside/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var (
	cfgAPIKey       string
	cfgOutputFormat string
	cfgVerbose      bool
	appConfig       *config.Config
)

const skipOutputValidationAnnotation = "riverside/skipOutputValidation"

func skipsOutputValidation(cmd *cobra.Command) bool {
	for c := cmd; c != nil; c = c.Parent() {
		if c.Annotations[skipOutputValidationAnnotation] == "true" {
			return true
		}
		if c.Name() == "completion" {
			return true
		}
	}
	return false
}

var rootCmd = &cobra.Command{
	Use:   "riverside",
	Short: "CLI for the Riverside.fm Business API",
	Long:  "A command-line interface for retrieving Riverside.fm productions, recordings, exports, downloads, and webinar registrants.",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: existing config could not be loaded (%v); continuing with env and defaults\n", err)
		}
		if cfg == nil {
			cfg = &config.Config{}
		}
		appConfig = cfg

		if cmd.Flags().Changed("output") {
			appConfig.OutputFormat = cfgOutputFormat
		}
		if cmd.Flags().Changed("verbose") {
			appConfig.Verbose = cfgVerbose
		}
		if appConfig.OutputFormat == "" {
			appConfig.OutputFormat = config.DefaultOutputFormat
		}
		if skipsOutputValidation(cmd) {
			return nil
		}
		if !output.IsValidFormat(output.Format(appConfig.OutputFormat)) {
			return fmt.Errorf("invalid output format %q: must be one of json, table, csv", appConfig.OutputFormat)
		}
		return validateRequiredStringFlags(cmd)
	},
}

func validateRequiredStringFlags(cmd *cobra.Command) error {
	var empty []string
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		ann, ok := f.Annotations[cobra.BashCompOneRequiredFlag]
		if !ok || len(ann) == 0 || ann[0] != "true" {
			return
		}
		if f.Value.Type() != "string" || !f.Changed {
			return
		}
		if strings.TrimSpace(f.Value.String()) == "" {
			empty = append(empty, f.Name)
		}
	})
	if len(empty) > 0 {
		return fmt.Errorf(`required flag(s) "%s" must not be empty`, strings.Join(empty, `", "`))
	}
	return nil
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&cfgAPIKey, "api-key", "k", "", "API key (env: RIVERSIDE_API_KEY)")
	rootCmd.PersistentFlags().StringVarP(&cfgOutputFormat, "output", "o", "", "Output format: json, table, csv (default: json)")
	rootCmd.PersistentFlags().BoolVarP(&cfgVerbose, "verbose", "v", false, "Verbose output (shows request/response details)")
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

var testClientOpts []client.Option

func newClient() (*client.Client, error) {
	apiKey, err := config.GetAPIKey(cfgAPIKey, appConfig)
	if err != nil {
		return nil, err
	}

	opts := []client.Option{}
	if appConfig != nil && appConfig.Verbose {
		opts = append(opts, client.WithVerbose(true))
	}
	opts = append(opts, testClientOpts...)

	return client.New(apiKey, opts...), nil
}

func getOutputFormat() output.Format {
	if appConfig != nil && appConfig.OutputFormat != "" {
		return output.Format(appConfig.OutputFormat)
	}
	return output.FormatJSON
}

func printResult(data interface{}) error {
	format := getOutputFormat()
	out, footer, err := output.FormatOutput(data, format)
	if err != nil {
		return fmt.Errorf("formatting output: %w", err)
	}
	if !(format == output.FormatCSV && out == "") {
		fmt.Println(out)
	}
	if footer != "" {
		if format == output.FormatCSV {
			fmt.Fprintln(os.Stderr, footer)
		} else {
			fmt.Println(footer)
		}
	}
	return nil
}

func printRawJSON(data []byte) error {
	if len(bytes.TrimSpace(data)) == 0 {
		return printResult(map[string]interface{}{"success": true})
	}
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return fmt.Errorf("parsing response: %w", err)
	}
	return printResult(v)
}

func printMutationAck(data []byte) error {
	if len(bytes.TrimSpace(data)) == 0 {
		return printResult(map[string]interface{}{"success": true})
	}
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return fmt.Errorf("parsing response: %w", err)
	}
	if m, ok := v.(map[string]interface{}); ok && len(m) == 0 {
		return printResult(map[string]interface{}{"success": true})
	}
	return printResult(v)
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseBodyJSON(bodyJSON, bodyFile string) (map[string]interface{}, error) {
	raw, err := readBodyJSONRaw(bodyJSON, bodyFile)
	if err != nil || raw == nil {
		return nil, err
	}

	var body map[string]interface{}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, fmt.Errorf("parsing body json: %w", err)
	}
	return body, nil
}

func readBodyJSONRaw(bodyJSON, bodyFile string) ([]byte, error) {
	switch {
	case bodyJSON != "" && bodyFile != "":
		return nil, fmt.Errorf("only one of --body-json and --body-file may be set")
	case bodyJSON != "":
		return []byte(bodyJSON), nil
	case bodyFile == "-":
		raw, err := readAllStdin()
		if err != nil {
			return nil, fmt.Errorf("reading stdin: %w", err)
		}
		return raw, nil
	case bodyFile != "":
		raw, err := os.ReadFile(bodyFile)
		if err != nil {
			return nil, fmt.Errorf("reading body file: %w", err)
		}
		return raw, nil
	}
	return nil, nil
}

func readJSONValue(inline, filePath, inlineFlag, fileFlag string) (interface{}, error) {
	switch {
	case inline != "" && filePath != "":
		return nil, fmt.Errorf("only one of --%s and --%s may be set", inlineFlag, fileFlag)
	case inline == "" && filePath == "":
		return nil, nil
	}

	var raw []byte
	var err error
	if inline != "" {
		raw = []byte(inline)
	} else if filePath == "-" {
		raw, err = readAllStdin()
		if err != nil {
			return nil, fmt.Errorf("reading stdin: %w", err)
		}
	} else {
		raw, err = os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", fileFlag, err)
		}
	}

	var v interface{}
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("parsing %s json: %w", inlineFlag, err)
	}
	return v, nil
}

func readAllStdin() ([]byte, error) {
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		return raw, err
	}
	return raw, nil
}
