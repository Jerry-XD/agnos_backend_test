package models

var (
	DefaultPage = 1
	DefaultSize = 20
)

type PageInformation struct {
	Page                  int   `json:"page,omitempty"`
	Size                  int   `json:"size,omitempty"`
	TotalNumberOfEntities int64 `json:"total_number_of_entities,omitempty"`
	TotalNumberOfPages    int   `json:"total_number_of_pages,omitempty"`
}

type Page struct {
	PageInformation *PageInformation `json:"page_information,omitempty"`
	Entities        interface{}      `json:"entities,omitempty"`
}

func NewPage(info *PageInformation, entities interface{}) *Page {
	return &Page{PageInformation: info, Entities: entities}
}

// PageForm is embedded into request DTOs to accept pagination query params
// (gin binds query strings via the `form` tag) and satisfies repositories.PageForm.
type PageForm struct {
	OrderBy string
	Page    int    `json:"page,omitempty" form:"page"`
	Size    int    `json:"size,omitempty" form:"size"`
	Sort    string `json:"sort,omitempty" form:"sort"`
	Reverse bool   `json:"reverse,omitempty" form:"reverse"`
}

func (f *PageForm) GetPage() int {
	if f.Page == 0 {
		f.Page = DefaultPage
	}
	return f.Page
}

func (f *PageForm) GetSize() int {
	if f.Size == 0 {
		f.Size = DefaultSize
	}
	return f.Size
}

func (f *PageForm) GetSort() string    { return f.Sort }
func (f *PageForm) GetReverse() bool   { return f.Reverse }
func (f *PageForm) GetOrderBy() string { return f.OrderBy }
