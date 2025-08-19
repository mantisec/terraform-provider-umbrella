package provider

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// -----------------------------------------------------------------------------
// Custom Logic Framework
// -----------------------------------------------------------------------------

// CustomLogicContext provides context and data for custom logic functions
type CustomLogicContext struct {
	ResourceName string
	ResourceType string
	Data         map[string]interface{}
	Client       *APIClient
}

// PreCreateValidator is a function that validates data before resource creation
type PreCreateValidator func(ctx context.Context, logicCtx *CustomLogicContext) diag.Diagnostics

// PostCreateHook is a function called after successful resource creation
type PostCreateHook func(ctx context.Context, logicCtx *CustomLogicContext) error

// PreUpdateValidator is a function that validates data before resource update
type PreUpdateValidator func(ctx context.Context, logicCtx *CustomLogicContext) diag.Diagnostics

// PostUpdateHook is a function called after successful resource update
type PostUpdateHook func(ctx context.Context, logicCtx *CustomLogicContext) error

// PreDeleteValidator is a function that validates before resource deletion
type PreDeleteValidator func(ctx context.Context, logicCtx *CustomLogicContext) diag.Diagnostics

// PostDeleteHook is a function called after successful resource deletion
type PostDeleteHook func(ctx context.Context, logicCtx *CustomLogicContext) error

// CustomLogicRegistry holds all registered custom logic functions
type CustomLogicRegistry struct {
	preCreateValidators map[string]PreCreateValidator
	postCreateHooks     map[string]PostCreateHook
	preUpdateValidators map[string]PreUpdateValidator
	postUpdateHooks     map[string]PostUpdateHook
	preDeleteValidators map[string]PreDeleteValidator
	postDeleteHooks     map[string]PostDeleteHook
}

// Global registry instance
var globalRegistry = NewCustomLogicRegistry()

// NewCustomLogicRegistry creates a new registry for custom logic functions
func NewCustomLogicRegistry() *CustomLogicRegistry {
	return &CustomLogicRegistry{
		preCreateValidators: make(map[string]PreCreateValidator),
		postCreateHooks:     make(map[string]PostCreateHook),
		preUpdateValidators: make(map[string]PreUpdateValidator),
		postUpdateHooks:     make(map[string]PostUpdateHook),
		preDeleteValidators: make(map[string]PreDeleteValidator),
		postDeleteHooks:     make(map[string]PostDeleteHook),
	}
}

// RegisterPreCreateValidator registers a pre-create validator function
func RegisterPreCreateValidator(name string, validator PreCreateValidator) {
	globalRegistry.preCreateValidators[name] = validator
}

// RegisterPostCreateHook registers a post-create hook function
func RegisterPostCreateHook(name string, hook PostCreateHook) {
	globalRegistry.postCreateHooks[name] = hook
}

// RegisterPreUpdateValidator registers a pre-update validator function
func RegisterPreUpdateValidator(name string, validator PreUpdateValidator) {
	globalRegistry.preUpdateValidators[name] = validator
}

// RegisterPostUpdateHook registers a post-update hook function
func RegisterPostUpdateHook(name string, hook PostUpdateHook) {
	globalRegistry.postUpdateHooks[name] = hook
}

// RegisterPreDeleteValidator registers a pre-delete validator function
func RegisterPreDeleteValidator(name string, validator PreDeleteValidator) {
	globalRegistry.preDeleteValidators[name] = validator
}

// RegisterPostDeleteHook registers a post-delete hook function
func RegisterPostDeleteHook(name string, hook PostDeleteHook) {
	globalRegistry.postDeleteHooks[name] = hook
}

// CallPreCreateValidator calls a pre-create validator by name
func (r *CustomLogicRegistry) CallPreCreateValidator(ctx context.Context, name string, logicCtx *CustomLogicContext) diag.Diagnostics {
	var diags diag.Diagnostics

	if name == "" {
		return diags
	}

	validator, exists := r.preCreateValidators[name]
	if !exists {
		diags.AddError(
			"Custom Logic Error",
			fmt.Sprintf("Pre-create validator '%s' not found in registry", name),
		)
		return diags
	}

	return validator(ctx, logicCtx)
}

// CallPostCreateHook calls a post-create hook by name
func (r *CustomLogicRegistry) CallPostCreateHook(ctx context.Context, name string, logicCtx *CustomLogicContext) error {
	if name == "" {
		return nil
	}

	hook, exists := r.postCreateHooks[name]
	if !exists {
		return fmt.Errorf("post-create hook '%s' not found in registry", name)
	}

	return hook(ctx, logicCtx)
}

// CallPreUpdateValidator calls a pre-update validator by name
func (r *CustomLogicRegistry) CallPreUpdateValidator(ctx context.Context, name string, logicCtx *CustomLogicContext) diag.Diagnostics {
	var diags diag.Diagnostics

	if name == "" {
		return diags
	}

	validator, exists := r.preUpdateValidators[name]
	if !exists {
		diags.AddError(
			"Custom Logic Error",
			fmt.Sprintf("Pre-update validator '%s' not found in registry", name),
		)
		return diags
	}

	return validator(ctx, logicCtx)
}

// CallPostUpdateHook calls a post-update hook by name
func (r *CustomLogicRegistry) CallPostUpdateHook(ctx context.Context, name string, logicCtx *CustomLogicContext) error {
	if name == "" {
		return nil
	}

	hook, exists := r.postUpdateHooks[name]
	if !exists {
		return fmt.Errorf("post-update hook '%s' not found in registry", name)
	}

	return hook(ctx, logicCtx)
}

// CallPreDeleteValidator calls a pre-delete validator by name
func (r *CustomLogicRegistry) CallPreDeleteValidator(ctx context.Context, name string, logicCtx *CustomLogicContext) diag.Diagnostics {
	var diags diag.Diagnostics

	if name == "" {
		return diags
	}

	validator, exists := r.preDeleteValidators[name]
	if !exists {
		diags.AddError(
			"Custom Logic Error",
			fmt.Sprintf("Pre-delete validator '%s' not found in registry", name),
		)
		return diags
	}

	return validator(ctx, logicCtx)
}

// CallPostDeleteHook calls a post-delete hook by name
func (r *CustomLogicRegistry) CallPostDeleteHook(ctx context.Context, name string, logicCtx *CustomLogicContext) error {
	if name == "" {
		return nil
	}

	hook, exists := r.postDeleteHooks[name]
	if !exists {
		return fmt.Errorf("post-delete hook '%s' not found in registry", name)
	}

	return hook(ctx, logicCtx)
}

// GetRegistry returns the global custom logic registry
func GetRegistry() *CustomLogicRegistry {
	return globalRegistry
}

// -----------------------------------------------------------------------------
// Helper functions for common validation patterns
// -----------------------------------------------------------------------------

// ValidateRequired checks if required fields are present in the data
func ValidateRequired(data map[string]interface{}, fields []string) diag.Diagnostics {
	var diags diag.Diagnostics

	for _, field := range fields {
		if value, exists := data[field]; !exists || value == nil || value == "" {
			diags.AddError(
				"Validation Error",
				fmt.Sprintf("Required field '%s' is missing or empty", field),
			)
		}
	}

	return diags
}

// ValidateStringLength validates string length constraints
func ValidateStringLength(data map[string]interface{}, field string, minLen, maxLen int) diag.Diagnostics {
	var diags diag.Diagnostics

	value, exists := data[field]
	if !exists {
		return diags
	}

	strValue, ok := value.(string)
	if !ok {
		diags.AddError(
			"Validation Error",
			fmt.Sprintf("Field '%s' must be a string", field),
		)
		return diags
	}

	if len(strValue) < minLen {
		diags.AddError(
			"Validation Error",
			fmt.Sprintf("Field '%s' must be at least %d characters long", field, minLen),
		)
	}

	if maxLen > 0 && len(strValue) > maxLen {
		diags.AddError(
			"Validation Error",
			fmt.Sprintf("Field '%s' must be no more than %d characters long", field, maxLen),
		)
	}

	return diags
}

// LogInfo logs an informational message
func LogInfo(message string, args ...interface{}) {
	log.Printf("[INFO] Custom Logic: "+message, args...)
}

// LogError logs an error message
func LogError(message string, args ...interface{}) {
	log.Printf("[ERROR] Custom Logic: "+message, args...)
}
