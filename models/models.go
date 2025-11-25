package models

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	BranchID int    `json:"branch_id"`
}

type Branch struct {
	ID   int    `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type Category struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
	Name string `json:"name"`
}

type InventoryItem struct {
	ID                 int     `json:"id"`
	CategoryID         *int    `json:"category_id"`
	CategoryName       string  `json:"category_name"`
	CategoryType       string  `json:"category_type"`
	Name               *string `json:"name"`
	Description        string  `json:"description"`
	SerialNumber       string  `json:"serial_number"`
	LicenseKey         string  `json:"license_key"`
	PurchaseDate       string  `json:"purchase_date"`
	WarrantyExpiry     string  `json:"warranty_expiry"`
	Merek              string  `json:"merek"`
	Cost               float64 `json:"cost"`
	Manufacturer       string  `json:"manufacturer"`
	ModelVersion       string  `json:"model_version"`
	AssetTag           string  `json:"asset_tag"`
	RoomOrSublocation  string  `json:"room_or_sublocation"`
	Status             string  `json:"status"`
	RamMemory          string  `json:"ram_memory"`
	StorageCapacity    string  `json:"storage_capacity"`
	OperatingSystem    string  `json:"operating_system"`
	ProcessorCpu       string  `json:"processor_cpu"`
	CustomSpecsJSON    string  `json:"custom_specs_json"`
	// Assignment fields
	DivisionID         *int    `json:"division_id"`
	DivisionName       string  `json:"division_name"`
	BranchID           *int    `json:"branch_id"`
	BranchName         string  `json:"branch_name"`
	AssignedTo         string  `json:"assigned_to"`
	AssignedDate       string  `json:"assigned_date"`
	ReturnDate         string  `json:"return_date"`
	AssignmentNotes    string  `json:"assignment_notes"`
	UpdatedAt          string  `json:"updated_at"`
	AgeDays            int     `json:"age_days"`
}

type Division struct {
	ID       int    `json:"id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	BranchID *int   `json:"branch_id"`
	BranchName string `json:"branch_name"`
}

type InventoryLog struct {
	ID                int    `json:"id"`
	InventoryID       int    `json:"inventory_id"`
	EventType         string `json:"event_type"`
	DetailNotes       string `json:"detail_notes"`
	EffectiveDate     string `json:"effective_date"`
	RelatedUser       string `json:"related_user"`
	RelatedBranchID   *int   `json:"related_branch_id"`
	RelatedBranchName string `json:"related_branch_name"`
	RelatedDivisionID *int   `json:"related_division_id"`
	RelatedDivisionName string `json:"related_division_name"`
}

type DashboardStats struct {
	TotalItems        int `json:"total_items"`
	PlanningItems     int `json:"planning_items"`
	AcquitingItems    int `json:"acquiting_items"`
	UsingItems        int `json:"using_items"`
	MaintainingItems  int `json:"maintaining_items"`
	DisposingItems    int `json:"disposing_items"`
	TotalBranches     int `json:"total_branches"`
	TotalCategories   int `json:"total_categories"`
	TotalDivisions    int `json:"total_divisions"`
}
