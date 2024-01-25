package structure

type Data struct {
	Output    string
	ErrorNum  int
	ErrorText string
}

type Artist struct {
	Id           int                 `json:"id"`
	Name         string              `json:"name"`
	Image        string              `json:"image"`
	CreationDate int                 `json:"creationDate"`
	FirstAlbum   string              `json:"firstAlbum"`
	Members      []string            `json:"members"`
	Relation     string              `json:"relations"`
	Concerts     map[string][]string `json:"datesLocations"`
}

type Location struct {
	// Définissez les champs de la structure Location
	Id        int      `json:"id"`
	Locations []string `json:"locations"`
}

type Date struct {
	// Définissez les champs de la structure Date
	Id    int      `json:"id"`
	Dates []string `json:"dates"`
}
type relation struct {
	ID       int                 `json:"id"`
	Concerts map[string][]string `json:"datesLocations"`
}

type Relation struct {
	// Définissez les champs de la structure Relation
	Id             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

type SearchResult struct {
	Id           int      `json:"id"`
	Name         string   `json:"name"`
	Image        string   `json:"image"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Members      []string `json:"members"`
	Loc          []string `json:"locations"`
}
