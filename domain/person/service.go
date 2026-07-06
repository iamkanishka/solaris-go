package person

import (
	"context"
	"fmt"

	"github.com/iamkanishka/solaris-go/internal/transport"
	"github.com/iamkanishka/solaris-go/pkg/pagination"
)

// Service handles all /v1/persons API endpoints.
type Service struct {
	http *transport.HTTPClient
}

// NewService creates a Service backed by the given HTTP client.
func NewService(hc *transport.HTTPClient) *Service { return &Service{http: hc} }

// ── CRUD ──────────────────────────────────────────────────────────────────────

// Create creates a new person record.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Person, error) {
	var out Person
	return &out, s.http.Post(ctx, "/v1/persons", params, &out, nil)
}

// Get retrieves a person by ID.
func (s *Service) Get(ctx context.Context, personID string) (*Person, error) {
	var out Person
	return &out, s.http.Get(ctx, "/v1/persons/"+personID, &out, nil)
}

// Update patches an existing person.
func (s *Service) Update(ctx context.Context, personID string, params UpdateParams) (*Person, error) {
	var out Person
	return &out, s.http.Patch(ctx, "/v1/persons/"+personID, params, &out, nil)
}

// List returns a lazy page iterator over all persons.
func (s *Service) List(_ context.Context, params transport.ListParams) *pagination.PageIter[Person] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[Person], error) {
		q := params.ToQuery()
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[Person]
		return &page, s.http.ListPage(ctx, "/v1/persons", q, &page)
	})
}

// ── Mobile numbers ─────────────────────────────────────────────────────────────

// CreateMobileNumber registers a mobile number for a person.
func (s *Service) CreateMobileNumber(ctx context.Context, personID, number string) (*MobileNumber, error) {
	var out MobileNumber
	return &out, s.http.Post(ctx, "/v1/persons/"+personID+"/mobile_number",
		map[string]string{"number": number}, &out, nil)
}

// GetMobileNumber retrieves the registered mobile number.
func (s *Service) GetMobileNumber(ctx context.Context, personID string) (*MobileNumber, error) {
	var out MobileNumber
	return &out, s.http.Get(ctx, "/v1/persons/"+personID+"/mobile_number", &out, nil)
}

// DeleteMobileNumber deletes the registered mobile number.
func (s *Service) DeleteMobileNumber(ctx context.Context, personID string) error {
	return s.http.Delete(ctx, "/v1/persons/"+personID+"/mobile_number", nil)
}

// AuthorizeMobileNumber sends an OTP SMS to the person's mobile number.
func (s *Service) AuthorizeMobileNumber(ctx context.Context, personID string) error {
	return s.http.Post(ctx, "/v1/persons/"+personID+"/mobile_number/authorize",
		map[string]string{}, nil, nil)
}

// ConfirmMobileNumber confirms the mobile number with the received OTP.
func (s *Service) ConfirmMobileNumber(ctx context.Context, personID, otp string) (*MobileNumber, error) {
	var out MobileNumber
	return &out, s.http.Post(ctx, "/v1/persons/"+personID+"/mobile_number/confirm",
		map[string]string{"token": otp}, &out, nil)
}

// ReauthorizeMobileNumber requests a fresh 2FA challenge for the mobile number.
func (s *Service) ReauthorizeMobileNumber(ctx context.Context, personID string) error {
	return s.http.Post(ctx, "/v1/persons/"+personID+"/mobile_number/reauthorize",
		map[string]string{}, nil, nil)
}

// ── Tax identifications ────────────────────────────────────────────────────────

// CreateTaxIdentification creates a tax identification record.
func (s *Service) CreateTaxIdentification(ctx context.Context, personID string, params CreateTaxIdentificationParams) (*TaxIdentification, error) {
	var out TaxIdentification
	return &out, s.http.Post(ctx, "/v1/persons/"+personID+"/tax_identifications", params, &out, nil)
}

// ListTaxIdentifications lists all tax identifications for a person.
func (s *Service) ListTaxIdentifications(ctx context.Context, personID string) ([]TaxIdentification, error) {
	var out []TaxIdentification
	err := s.http.Get(ctx, "/v1/persons/"+personID+"/tax_identifications", &out, nil)
	return out, err
}

// GetTaxIdentification retrieves a specific tax identification.
func (s *Service) GetTaxIdentification(ctx context.Context, personID, taxIDID string) (*TaxIdentification, error) {
	var out TaxIdentification
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/tax_identifications/%s", personID, taxIDID), &out, nil)
}

// UpdateTaxIdentification updates a tax identification.
func (s *Service) UpdateTaxIdentification(ctx context.Context, personID, taxIDID string, params CreateTaxIdentificationParams) (*TaxIdentification, error) {
	var out TaxIdentification
	return &out, s.http.Patch(ctx,
		fmt.Sprintf("/v1/persons/%s/tax_identifications/%s", personID, taxIDID), params, &out, nil)
}

// ── Documents ──────────────────────────────────────────────────────────────────

// UploadDocument uploads a document for a person using multipart/form-data.
func (s *Service) UploadDocument(ctx context.Context, personID string, params UploadDocumentParams) (*Document, error) {
	ct := params.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	dt := string(params.DocumentType)
	if dt == "" {
		dt = string(DocumentTypeOther)
	}
	fields := map[string]string{
		"document_type":       dt,
		"customer_accessible": boolStr(params.CustomerAccessible),
	}
	var out Document
	return &out, s.http.Upload(ctx, "/v1/persons/"+personID+"/documents",
		fields, "file", params.Filename, ct, params.Data, &out)
}

// ListDocuments lists all documents for a person.
func (s *Service) ListDocuments(ctx context.Context, personID string) ([]Document, error) {
	var out []Document
	err := s.http.Get(ctx, "/v1/persons/"+personID+"/documents", &out, nil)
	return out, err
}

// GetDocument retrieves document metadata.
func (s *Service) GetDocument(ctx context.Context, personID, documentID string) (*Document, error) {
	var out Document
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/documents/%s/metadata", personID, documentID), &out, nil)
}

// UpdateDocument updates document attributes.
func (s *Service) UpdateDocument(ctx context.Context, personID, documentID string, params map[string]interface{}) (*Document, error) {
	var out Document
	return &out, s.http.Patch(ctx,
		fmt.Sprintf("/v1/persons/%s/documents/%s", personID, documentID), params, &out, nil)
}

// DeleteDocument deletes a document.
func (s *Service) DeleteDocument(ctx context.Context, personID, documentID string) error {
	return s.http.Delete(ctx, fmt.Sprintf("/v1/persons/%s/documents/%s", personID, documentID), nil)
}

// UploadIdentificationDocument uploads a KYC identification document.
func (s *Service) UploadIdentificationDocument(ctx context.Context, personID string, params UploadIDDocumentParams) (*Document, error) {
	ct := params.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	fields := map[string]string{}
	if params.DocumentType != "" {
		fields["document_type"] = string(params.DocumentType)
	}
	if params.Side != "" {
		fields["side"] = params.Side
	}
	var out Document
	return &out, s.http.Upload(ctx, "/v1/persons/"+personID+"/identification_documents",
		fields, "file", params.Filename, ct, params.Data, &out)
}

// ListIdentificationDocuments lists identification documents for a person.
func (s *Service) ListIdentificationDocuments(ctx context.Context, personID string) ([]Document, error) {
	var out []Document
	err := s.http.Get(ctx, "/v1/persons/"+personID+"/identification_documents", &out, nil)
	return out, err
}

// ── Authorized persons ─────────────────────────────────────────────────────────

// AddAuthorizedPerson adds an authorized person to this person's account.
func (s *Service) AddAuthorizedPerson(ctx context.Context, personID, authorizedPersonID string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx, "/v1/persons/"+personID+"/authorized_persons",
		map[string]string{"person_id": authorizedPersonID}, &out, nil)
	return out, err
}

// ListAuthorizedPersons lists authorized persons on a person's account.
func (s *Service) ListAuthorizedPersons(ctx context.Context, personID string) ([]map[string]interface{}, error) {
	var out []map[string]interface{}
	err := s.http.Get(ctx, "/v1/persons/"+personID+"/authorized_persons", &out, nil)
	return out, err
}

// RemoveAuthorizedPerson removes an authorized person.
func (s *Service) RemoveAuthorizedPerson(ctx context.Context, personID, authorizedPersonID string) error {
	return s.http.Delete(ctx,
		fmt.Sprintf("/v1/persons/%s/authorized_persons/%s", personID, authorizedPersonID), nil)
}

// ── Language settings ─────────────────────────────────────────────────────────

// SetLanguage sets the preferred communication language for a person.
func (s *Service) SetLanguage(ctx context.Context, personID, language string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx, "/v1/persons/"+personID+"/settings",
		map[string]string{"language": language}, &out, nil)
	return out, err
}

// GetLanguage retrieves the person's language settings.
func (s *Service) GetLanguage(ctx context.Context, personID string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Get(ctx, "/v1/persons/"+personID+"/settings", &out, nil)
	return out, err
}

// ── Sandbox helpers ─────────────────────────────────────────────────────────────

// SandboxSimulateIDDocumentExpiry triggers an expired ID document for testing.
// Sandbox only.
func (s *Service) SandboxSimulateIDDocumentExpiry(ctx context.Context, personID string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.http.Post(ctx, "/v1/persons/"+personID+"/test_id_document_update",
		map[string]string{}, &out, nil)
	return out, err
}

// ── helpers ───────────────────────────────────────────────────────────────────

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
