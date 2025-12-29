package generator

// Handler template for HTTP request handling
const handlerTemplate = `package {{.LowerCase}}

import (
	"github.com/gin-gonic/gin"
)

// {{.HandlerName}} handles HTTP requests for {{.Name}}
type {{.HandlerName}} struct {
	// Add dependencies here (services, repositories, etc.)
}

// New{{.HandlerName}} creates a new instance of {{.HandlerName}}
func New{{.HandlerName}}() *{{.HandlerName}} {
	return &{{.HandlerName}}{}
}

// Create handles POST /{{.LowerCase}} requests
func (h *{{.HandlerName}}) Create(c *gin.Context) {
	// Implement create logic
}

// Get handles GET /{{.LowerCase}}/:id requests  
func (h *{{.HandlerName}}) Get(c *gin.Context) {
	// Implement get by ID logic
}

// Update handles PUT /{{.LowerCase}}/:id requests
func (h *{{.HandlerName}}) Update(c *gin.Context) {
	// Implement update logic
}

// Delete handles DELETE /{{.LowerCase}}/:id requests
func (h *{{.HandlerName}}) Delete(c *gin.Context) {
	// Implement delete logic
}

// List handles GET /{{.LowerCase}} requests
func (h *{{.HandlerName}}) List(c *gin.Context) {
	// Implement list logic
}
`

// Request template for HTTP request DTOs
const requestTemplate = `package {{.LowerCase}}

// Create{{.Name}}Request defines the request structure for creating a {{.Name}}
type Create{{.Name}}Request struct {
	// Add request fields here
	Name string ` + "`json:\"name\" binding:\"required\"`" + `
}

// Update{{.Name}}Request defines the request structure for updating a {{.Name}}  
type Update{{.Name}}Request struct {
	// Add request fields here
	Name string ` + "`json:\"name\"`" + `
}
`

// Response template for HTTP response DTOs
const responseTemplate = `package {{.LowerCase}}

// {{.Name}}Response defines the response structure for {{.Name}} data
type {{.Name}}Response struct {
	ID   uint   ` + "`json:\"id\"`" + `
	Name string ` + "`json:\"name\"`" + `
	// Add additional response fields here
}

// {{.Name}}ListResponse defines the response structure for {{.Name}} list
type {{.Name}}ListResponse struct {
	Data  []{{.Name}}Response ` + "`json:\"data\"`" + `
	Total int64               ` + "`json:\"total\"`" + `
	Page  int                 ` + "`json:\"page\"`" + `
	Limit int                 ` + "`json:\"limit\"`" + `
}
`

// Entity template for domain entities
const entityTemplate = `package {{.LowerCase}}

import "time"

// {{.Name}} represents the {{.Name}} domain entity
type {{.Name}} struct {
	ID        uint
	CreatedAt time.Time
	UpdatedAt time.Time
	// Add entity fields here
	Name string
}
`

// Repository template for data access contracts
const repositoryTemplate = `package {{.LowerCase}}

// Repository defines the data access contract for {{.Name}} entities
type Repository interface {
	// FindByID finds a {{.Name}} by its ID
	FindByID(id uint) (error, *{{.Name}})
	
	// Create persists a new {{.Name}} entity
	Create({{.LowerCase}} *{{.Name}}) (error, *{{.Name}})
	
	// Update updates an existing {{.Name}} entity  
	Update({{.LowerCase}} *{{.Name}}) (error, *{{.Name}})
	
	// Delete removes a {{.Name}} entity by ID
	Delete(id uint) error
	
	// List retrieves a paginated list of {{.Name}} entities
	List(offset, limit int) (error, []{{.Name}}, int64)
	
	// FindByName finds a {{.Name}} by name
	FindByName(name string) (error, *{{.Name}})
}
`

// Service template for business logic contracts
const serviceTemplate = `package {{.LowerCase}}

// Service defines the business logic contract for {{.Name}} operations
type Service interface {
	// Get{{.Name}}ByID retrieves a {{.Name}} by ID
	Get{{.Name}}ByID(id uint) (error, *{{.Name}})
	
	// Create{{.Name}} creates a new {{.Name}}
	Create{{.Name}}({{.LowerCase}} *{{.Name}}) (error, *{{.Name}})
	
	// Update{{.Name}} updates an existing {{.Name}}
	Update{{.Name}}({{.LowerCase}} *{{.Name}}) (error, *{{.Name}})
	
	// Delete{{.Name}} deletes a {{.Name}} by ID
	Delete{{.Name}}(id uint) error
	
	// List{{.Name}}s retrieves a paginated list of {{.Name}}s
	List{{.Name}}s(offset, limit int) (error, []{{.Name}}, int64)
}
`

// Value template for value objects
const valueTemplate = `package {{.LowerCase}}

// {{.Name}}Status represents the status of a {{.Name}}
type {{.Name}}Status string

const (
	{{.Name}}StatusActive   {{.Name}}Status = "active"
	{{.Name}}StatusInactive {{.Name}}Status = "inactive"
	{{.Name}}StatusPending  {{.Name}}Status = "pending"
)

// {{.Name}}Type represents the type of a {{.Name}}
type {{.Name}}Type string

const (
	{{.Name}}TypeStandard {{.Name}}Type = "standard"
	{{.Name}}TypePremium  {{.Name}}Type = "premium"
)

// Validation rules and other value objects...
`
