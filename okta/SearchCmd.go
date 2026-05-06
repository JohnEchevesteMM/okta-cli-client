package okta

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/okta/okta-cli-client/sdk"
	"github.com/okta/okta-cli-client/utils"
	"github.com/spf13/cobra"
)

const searchQueryFlag = "query"

func NewSearchUsersCmd() *cobra.Command {
	var query string
	var limit int32

	cmd := &cobra.Command{
		Use:   "search",
		Long:  "Search Users by first name, last name, or email. Multi-word searches match first name plus last name.",
		Short: "Search Users",
		RunE: func(cmd *cobra.Command, args []string) error {
			q, err := normalizeSearchQuery(query)
			if err != nil {
				return err
			}

			req := apiClient.UserAPI.ListUsers(apiClient.GetConfig().Context)
			if expr, ok := userFullNameSearchExpression(q); ok {
				req = req.Search(expr)
			} else {
				req = req.Q(q)
			}
			if shouldApplySearchLimit(limit) {
				req = req.Limit(limit)
			}

			resp, err := req.Execute()
			return printAPIResponse(resp, err)
		},
	}

	registerSearchFlags(cmd, &query, &limit)
	return cmd
}

func init() {
	UserCmd.AddCommand(NewSearchUsersCmd())
}

func NewSearchGroupsCmd() *cobra.Command {
	var query string
	var limit int32

	cmd := &cobra.Command{
		Use:   "search",
		Long:  "Search Groups by group profile name. Partial search uses Okta's group query parameter.",
		Short: "Search Groups",
		RunE: func(cmd *cobra.Command, args []string) error {
			q, err := normalizeSearchQuery(query)
			if err != nil {
				return err
			}

			req := apiClient.GroupAPI.ListGroups(apiClient.GetConfig().Context).Q(q)
			if shouldApplySearchLimit(limit) {
				req = req.Limit(limit)
			}

			resp, err := req.Execute()
			return printAPIResponse(resp, err)
		},
	}

	registerSearchFlags(cmd, &query, &limit)
	return cmd
}

func init() {
	GroupCmd.AddCommand(NewSearchGroupsCmd())
}

func NewSearchApplicationsCmd() *cobra.Command {
	var query string
	var limit int32

	cmd := &cobra.Command{
		Use:   "search",
		Long:  "Search Applications by name or label. Okta's Applications API supports starts-with matching for partial searches.",
		Short: "Search Applications",
		RunE: func(cmd *cobra.Command, args []string) error {
			q, err := normalizeSearchQuery(query)
			if err != nil {
				return err
			}

			req := apiClient.ApplicationAPI.ListApplications(apiClient.GetConfig().Context).Q(q)
			if shouldApplySearchLimit(limit) {
				req = req.Limit(limit)
			}
			resp, err := req.Execute()
			return printAPIResponse(resp, err)
		},
	}

	registerSearchFlags(cmd, &query, &limit)
	return cmd
}

func init() {
	ApplicationCmd.AddCommand(NewSearchApplicationsCmd())
}

func registerSearchFlags(cmd *cobra.Command, query *string, limit *int32) {
	cmd.Flags().StringVarP(query, searchQueryFlag, "q", "", "Search query")
	cmd.Flags().Int32VarP(limit, "limit", "l", 0, "Maximum number of results to return")
	if err := cmd.MarkFlagRequired(searchQueryFlag); err != nil {
		panic(fmt.Errorf("failed to register search query flag %v", err))
	}
}

func normalizeSearchQuery(query string) (string, error) {
	q := strings.TrimSpace(query)
	if len(q) >= 2 {
		if (q[0] == '"' && q[len(q)-1] == '"') || (q[0] == '\'' && q[len(q)-1] == '\'') {
			q = strings.TrimSpace(q[1 : len(q)-1])
		}
	}
	if q == "" {
		return "", fmt.Errorf("search query cannot be empty")
	}
	return q, nil
}

func oktaSearchStringLiteral(value string) string {
	b, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Errorf("failed to encode Okta search string literal: %w", err))
	}
	return string(b)
}

func userFullNameSearchExpression(query string) (string, bool) {
	tokens := strings.Fields(query)
	if len(tokens) < 2 {
		return "", false
	}

	firstName := tokens[0]
	lastName := strings.Join(tokens[1:], " ")
	return fmt.Sprintf(
		"profile.firstName sw %s and profile.lastName sw %s",
		oktaSearchStringLiteral(firstName),
		oktaSearchStringLiteral(lastName),
	), true
}

func shouldApplySearchLimit(limit int32) bool {
	return limit > 0
}

func printAPIResponse(resp *sdk.APIResponse, err error) error {
	if err != nil {
		if resp != nil && resp.Body != nil {
			d, readErr := io.ReadAll(resp.Body)
			if readErr == nil {
				utils.PrettyPrintByte(d)
			}
		}
		return err
	}

	d, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	return utils.PrettyPrintByte(d)
}
