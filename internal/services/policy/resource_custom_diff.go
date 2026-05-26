package policy

import (
	"context"
	"fmt"

	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// mainCustomDiffFunc orchestrates all custom diff validations for Policies.
func mainCustomDiffFunc(ctx context.Context, diff *schema.ResourceDiff, i any) error {
	if err := sharedschemas.ValidateScopeDirectoryServiceUserGroupNames(ctx, diff, i); err != nil {
		return fmt.Errorf("validating scope directory service user/group names: %w", err)
	}

	if err := validateSelfServiceNotificationType(diff); err != nil {
		return err
	}

	return nil
}

// validateSelfServiceNotificationType enforces that notification_type is
// non-empty whenever notification = true. We can't express this with a
// per-attribute ValidateFunc because SDKv2 ValidateFuncs only see the value
// being validated, not sibling fields.
func validateSelfServiceNotificationType(diff *schema.ResourceDiff) error {
	ss, ok := diff.Get("self_service").([]any)
	if !ok || len(ss) == 0 || ss[0] == nil {
		return nil
	}
	if !diff.Get("self_service.0.notification").(bool) {
		return nil
	}
	if diff.Get("self_service.0.notification_type").(string) == "" {
		return fmt.Errorf("self_service.notification_type must be set to \"Self Service\" or \"Self Service and Notification Center\" when self_service.notification is true")
	}
	return nil
}
