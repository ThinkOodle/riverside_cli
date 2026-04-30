package cmd

import (
	"fmt"
	"strings"

	"github.com/riverside-cli/riverside/internal/api"
	"github.com/riverside-cli/riverside/internal/models"
	"github.com/spf13/cobra"
)

var (
	registrantEventID          string
	registrantEmail            string
	registrantFirstName        string
	registrantLastName         string
	registrantCustomFieldsJSON string
	registrantCustomFieldsFile string
	registrantBodyJSON         string
	registrantBodyFile         string
	registrantListLimit        int
	registrantListCursor       string
	registrantListSort         string
	registrantListOrder        string
	registrantListApproved     bool
	registrantListParticipated bool
	registrantListSearch       string
	registrantListUpdatedAfter string
	registrantListAll          bool
)

func init() {
	rootCmd.AddCommand(registrantCmd)
	registrantCmd.AddCommand(registrantCreateCmd)
	registrantCmd.AddCommand(registrantListCmd)

	registrantCreateCmd.Flags().StringVar(&registrantEventID, "event-id", "", "Webinar event ID")
	registrantCreateCmd.Flags().StringVar(&registrantEmail, "email", "", "Registrant email")
	registrantCreateCmd.Flags().StringVar(&registrantFirstName, "first-name", "", "Registrant first name")
	registrantCreateCmd.Flags().StringVar(&registrantLastName, "last-name", "", "Registrant last name")
	registrantCreateCmd.Flags().StringVar(&registrantCustomFieldsJSON, "custom-fields-json", "", "Custom fields JSON value (object or label/value array)")
	registrantCreateCmd.Flags().StringVar(&registrantCustomFieldsFile, "custom-fields-file", "", "Path to custom fields JSON file, or - for stdin")
	registrantCreateCmd.Flags().StringVar(&registrantBodyJSON, "body-json", "", "Full JSON request body; individual flags override matching keys")
	registrantCreateCmd.Flags().StringVar(&registrantBodyFile, "body-file", "", "Path to full JSON request body, or - for stdin")
	registrantCreateCmd.MarkFlagRequired("event-id")

	registrantListCmd.Flags().StringVar(&registrantEventID, "event-id", "", "Webinar event ID")
	registrantListCmd.Flags().IntVar(&registrantListLimit, "limit", 0, "Items per page (1-500)")
	registrantListCmd.Flags().StringVar(&registrantListCursor, "cursor", "", "Pagination cursor from page.next_cursor")
	registrantListCmd.Flags().StringVar(&registrantListSort, "sort", "", "Sort field: registeredAt, email, or name")
	registrantListCmd.Flags().StringVar(&registrantListOrder, "order", "", "Sort order: asc or desc")
	registrantListCmd.Flags().BoolVar(&registrantListApproved, "approved", false, "Filter by approval status")
	registrantListCmd.Flags().BoolVar(&registrantListParticipated, "participated", false, "Filter by live-session participation")
	registrantListCmd.Flags().StringVar(&registrantListSearch, "search", "", "Search across email, first name, and last name")
	registrantListCmd.Flags().StringVar(&registrantListUpdatedAfter, "updated-after", "", "Only return registrants updated after this ISO-8601 timestamp")
	registrantListCmd.Flags().BoolVar(&registrantListAll, "all", false, "Auto-paginate and return all registrants")
	registrantListCmd.MarkFlagRequired("event-id")
}

var registrantCmd = &cobra.Command{
	Use:     "registrant",
	Aliases: []string{"registrants"},
	Short:   "Manage webinar registrants",
}

var registrantCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a webinar registrant",
	RunE: func(cmd *cobra.Command, args []string) error {
		body, err := parseBodyJSON(registrantBodyJSON, registrantBodyFile)
		if err != nil {
			return err
		}
		if body == nil {
			body = map[string]interface{}{}
		}
		if cmd.Flags().Changed("email") {
			body["email"] = registrantEmail
		}
		if cmd.Flags().Changed("first-name") {
			body["first_name"] = registrantFirstName
		}
		if cmd.Flags().Changed("last-name") {
			body["last_name"] = registrantLastName
		}
		customFields, err := readJSONValue(registrantCustomFieldsJSON, registrantCustomFieldsFile, "custom-fields-json", "custom-fields-file")
		if err != nil {
			return err
		}
		if customFields != nil {
			body["custom_fields"] = customFields
		}

		req, err := registrantRequestFromBody(body)
		if err != nil {
			return err
		}
		c, err := newClient()
		if err != nil {
			return err
		}
		resp, err := api.NewRegistrantService(c).Create(registrantEventID, req)
		if err != nil {
			return err
		}
		return printResult(resp)
	},
}

var registrantListCmd = &cobra.Command{
	Use:   "list",
	Short: "List webinar registrants",
	RunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("limit") && (registrantListLimit < 1 || registrantListLimit > 500) {
			return fmt.Errorf("--limit must be between 1 and 500")
		}
		if registrantListSort != "" && registrantListSort != "registeredAt" && registrantListSort != "email" && registrantListSort != "name" {
			return fmt.Errorf("--sort must be one of registeredAt, email, name")
		}
		if registrantListOrder != "" && registrantListOrder != "asc" && registrantListOrder != "desc" {
			return fmt.Errorf("--order must be asc or desc")
		}

		params := models.ListRegistrantsParams{
			Limit:        registrantListLimit,
			Cursor:       registrantListCursor,
			Sort:         registrantListSort,
			Order:        registrantListOrder,
			Search:       registrantListSearch,
			UpdatedAfter: registrantListUpdatedAfter,
		}
		if cmd.Flags().Changed("approved") {
			params.Approved = &registrantListApproved
		}
		if cmd.Flags().Changed("participated") {
			params.Participated = &registrantListParticipated
		}

		c, err := newClient()
		if err != nil {
			return err
		}
		svc := api.NewRegistrantService(c)
		if registrantListAll {
			resp, err := svc.ListAll(registrantEventID, params)
			if err != nil {
				return err
			}
			return printResult(resp)
		}
		resp, err := svc.List(registrantEventID, params)
		if err != nil {
			return err
		}
		return printResult(resp)
	},
}

func registrantRequestFromBody(body map[string]interface{}) (models.CreateRegistrantRequest, error) {
	req := models.CreateRegistrantRequest{
		Email:        stringFromBody(body, "email"),
		FirstName:    stringFromBody(body, "first_name"),
		LastName:     stringFromBody(body, "last_name"),
		CustomFields: body["custom_fields"],
	}
	missing := []string{}
	if strings.TrimSpace(req.Email) == "" {
		missing = append(missing, "email")
	}
	if strings.TrimSpace(req.FirstName) == "" {
		missing = append(missing, "first_name")
	}
	if strings.TrimSpace(req.LastName) == "" {
		missing = append(missing, "last_name")
	}
	if len(missing) > 0 {
		return req, fmt.Errorf("missing required registrant field(s): %s", strings.Join(missing, ", "))
	}
	return req, nil
}

func stringFromBody(body map[string]interface{}, key string) string {
	v, ok := body[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}
