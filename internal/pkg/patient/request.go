package patient

// HISSearchRequest — id is a national_id or passport_id.
type HISSearchRequest struct {
	ID string `path:"id" validate:"required"`
}

// SearchRequest — all fields optional; results scoped to the staff's hospital.
type SearchRequest struct {
	NationalID  string `form:"national_id"`
	PassportID  string `form:"passport_id"`
	FirstName   string `form:"first_name"`
	MiddleName  string `form:"middle_name"`
	LastName    string `form:"last_name"`
	DateOfBirth string `form:"date_of_birth"`
	PhoneNumber string `form:"phone_number"`
	Email       string `form:"email"`
}
