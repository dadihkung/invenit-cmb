package controllers

import (
	"encoding/json"
	"fmt"
	"inventory-system/models"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationResult contains validation results
type ValidationResult struct {
	Valid  bool              `json:"valid"`
	Errors []ValidationError `json:"errors"`
}

// ValidateInventoryItem validates inventory item data
func ValidateInventoryItem(item *models.InventoryItem) ValidationResult {
	log.Printf("[DEBUG] Validation: Validating inventory item: %+v", item)
	
	result := ValidationResult{Valid: true, Errors: []ValidationError{}}
	
	// Optional fields validation
	if item.Name != nil && len(*item.Name) > 255 {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "name",
			Message: "Item name must be less than 255 characters",
		})
	}
	
	if item.CategoryID != nil && *item.CategoryID <= 0 {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "category_id",
			Message: "Valid category is required",
		})
	}
	
	// Optional field validations
	if item.SerialNumber != "" && len(item.SerialNumber) > 100 {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "serial_number",
			Message: "Serial number must be less than 100 characters",
		})
	}
	
	if item.Cost < 0 {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "cost",
			Message: "Cost cannot be negative",
		})
	}
	
	// Date validations
	if item.PurchaseDate != "" && !isValidDate(item.PurchaseDate) {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "purchase_date",
			Message: "Invalid purchase date format (use YYYY-MM-DD)",
		})
	}
	
	if item.WarrantyExpiry != "" && !isValidDate(item.WarrantyExpiry) {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "warranty_expiry",
			Message: "Invalid warranty expiry date format (use YYYY-MM-DD)",
		})
	}
	
	// Email validation if present
	if item.RoomOrSublocation != "" && strings.Contains(item.RoomOrSublocation, "@") {
		if !isValidEmail(item.RoomOrSublocation) {
			result.Errors = append(result.Errors, ValidationError{
				Field:   "room_or_sublocation",
				Message: "Invalid email format in room or sublocation field",
			})
		}
	}
	
	if len(result.Errors) > 0 {
		result.Valid = false
		log.Printf("[DEBUG] Validation: Item validation failed with %d errors", len(result.Errors))
	} else {
		log.Printf("[DEBUG] Validation: Item validation passed")
	}
	
	return result
}

// ValidateAssignment validates assignment data within inventory item
func ValidateAssignment(item *models.InventoryItem) ValidationResult {
	log.Printf("[DEBUG] Validation: Validating assignment for item: %+v", item)
	
	result := ValidationResult{Valid: true, Errors: []ValidationError{}}
	
	// Required fields for assignment
	if item.BranchID != nil && *item.BranchID <= 0 {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "branch_id",
			Message: "Valid branch is required",
		})
	}
	
	if strings.TrimSpace(item.Status) == "" {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "status",
			Message: "Status is required",
		})
	} else {
		validStatuses := []string{"available", "in-use", "maintenance", "retired"}
		if !contains(validStatuses, item.Status) {
			result.Errors = append(result.Errors, ValidationError{
				Field:   "status",
				Message: "Invalid status. Must be one of: " + strings.Join(validStatuses, ", "),
			})
		}
	}
	
	// Date validations
	if item.AssignedDate != "" && !isValidDate(item.AssignedDate) {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "assigned_date",
			Message: "Invalid assigned date format (use YYYY-MM-DD)",
		})
	}
	
	if item.ReturnDate != "" && !isValidDate(item.ReturnDate) {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "return_date",
			Message: "Invalid return date format (use YYYY-MM-DD)",
		})
	}
	
	// Business logic validations
	if item.AssignedDate != "" && item.ReturnDate != "" {
		assignedTime, _ := time.Parse("2006-01-02", item.AssignedDate)
		returnTime, _ := time.Parse("2006-01-02", item.ReturnDate)
		
		if returnTime.Before(assignedTime) {
			result.Errors = append(result.Errors, ValidationError{
				Field:   "return_date",
				Message: "Return date cannot be before assigned date",
			})
		}
	}
	
	if len(result.Errors) > 0 {
		result.Valid = false
		log.Printf("[DEBUG] Validation: Assignment validation failed with %d errors", len(result.Errors))
	} else {
		log.Printf("[DEBUG] Validation: Assignment validation passed")
	}
	
	return result
}

// ValidateBranch validates branch data
func ValidateBranch(branch *models.Branch) ValidationResult {
	log.Printf("[DEBUG] Validation: Validating branch: %+v", branch)
	
	result := ValidationResult{Valid: true, Errors: []ValidationError{}}
	
	if strings.TrimSpace(branch.Code) == "" {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "code",
			Message: "Branch code is required",
		})
	} else if len(branch.Code) > 10 {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "code",
			Message: "Branch code must be less than 10 characters",
		})
	}
	
	if strings.TrimSpace(branch.Name) == "" {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "name",
			Message: "Branch name is required",
		})
	} else if len(branch.Name) > 255 {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "name",
			Message: "Branch name must be less than 255 characters",
		})
	}
	
	if len(result.Errors) > 0 {
		result.Valid = false
		log.Printf("[DEBUG] Validation: Branch validation failed with %d errors", len(result.Errors))
	} else {
		log.Printf("[DEBUG] Validation: Branch validation passed")
	}
	
	return result
}

// ValidateCategory validates category data
func ValidateCategory(category *models.Category) ValidationResult {
	log.Printf("[DEBUG] Validation: Validating category: %+v", category)
	
	result := ValidationResult{Valid: true, Errors: []ValidationError{}}
	
	if strings.TrimSpace(category.Type) == "" {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "type",
			Message: "Category type is required",
		})
	} else {
		validTypes := []string{"Hardware", "Software", "Furniture", "Vehicle", "Other"}
		if !contains(validTypes, category.Type) {
			result.Errors = append(result.Errors, ValidationError{
				Field:   "type",
				Message: "Invalid type. Must be one of: " + strings.Join(validTypes, ", "),
			})
		}
	}
	
	if strings.TrimSpace(category.Name) == "" {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "name",
			Message: "Category name is required",
		})
	} else if len(category.Name) > 255 {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "name",
			Message: "Category name must be less than 255 characters",
		})
	}
	
	if len(result.Errors) > 0 {
		result.Valid = false
		log.Printf("[DEBUG] Validation: Category validation failed with %d errors", len(result.Errors))
	} else {
		log.Printf("[DEBUG] Validation: Category validation passed")
	}
	
	return result
}

// ValidateID validates numeric ID parameters
func ValidateID(idStr string, fieldName string) (int, ValidationResult) {
	result := ValidationResult{Valid: true, Errors: []ValidationError{}}
	
	if strings.TrimSpace(idStr) == "" {
		result.Errors = append(result.Errors, ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("%s is required", fieldName),
		})
		result.Valid = false
		return 0, result
	}
	
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		result.Errors = append(result.Errors, ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Invalid %s: must be a positive integer", fieldName),
		})
		result.Valid = false
		return 0, result
	}
	
	return id, result
}

// SendValidationError sends validation error response
func SendValidationError(w http.ResponseWriter, r *http.Request, validation ValidationResult) {
	log.Printf("[DEBUG] Validation: Sending validation error response with %d errors", len(validation.Errors))
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	
	response := map[string]interface{}{
		"error":      "Validation failed",
		"validation": validation,
		"timestamp":  time.Now(),
	}
	
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("[ERROR] Validation: Failed to encode validation error response: %v", err)
	}
}

// Helper functions
func isValidDate(dateStr string) bool {
	_, err := time.Parse("2006-01-02", dateStr)
	return err == nil
}

func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// SanitizeInput removes potentially dangerous characters
func SanitizeInput(input string) string {
	// Remove HTML tags and script content
	htmlRegex := regexp.MustCompile(`<[^>]*>`)
	sanitized := htmlRegex.ReplaceAllString(input, "")
	
	// Remove potential SQL injection patterns
	sqlPatterns := []string{
		`(?i)(union|select|insert|update|delete|drop|create|alter|exec|execute)`,
		`(?i)(script|javascript|vbscript|onload|onerror|onclick)`,
		`[<>\"'&]`,
	}
	
	for _, pattern := range sqlPatterns {
		regex := regexp.MustCompile(pattern)
		sanitized = regex.ReplaceAllString(sanitized, "")
	}
	
	return strings.TrimSpace(sanitized)
}