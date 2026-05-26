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

// validateSelfServiceNotificationType reads the self_service block from the
// resource diff and delegates the actual rule check to
// checkNotificationTypeRule. Split this way so the rule is unit-testable
// without constructing a full *schema.ResourceDiff (the SDK has no public
// test helper for ResourceDiff).
func validateSelfServiceNotificationType(diff *schema.ResourceDiff) error {
	ss, ok := diff.Get("self_service").([]any)
	if !ok || len(ss) == 0 || ss[0] == nil {
		return nil
	}
	return checkNotificationTypeRule(
		diff.Get("self_service.0.notification").(bool),
		diff.Get("self_service.0.notification_type").(string),
	)
}

// checkNotificationTypeRule keeps self_service.notification and
// self_service.notification_type in sync:
//
//   - notification = true  -> notification_type must be set (otherwise the
//     user has half-configured notifications)
//   - notification = false -> notification_type must be unset (Jamf does
//     not persist this field on policy resources, so a configured value
//     produces permanent plan drift on every refresh)
func checkNotificationTypeRule(notification bool, notificationType string) error {
	if notification {
		if notificationType == "" {
			return fmt.Errorf("self_service.notification_type must be set to \"Self Service\" or \"Self Service and Notification Center\" when self_service.notification is true")
		}
		return nil
	}
	if notificationType != "" {
		return fmt.Errorf("self_service.notification_type must be unset when self_service.notification is false; Jamf does not persist this field for policies, so setting it causes permanent plan drift")
	}
	return nil
}
