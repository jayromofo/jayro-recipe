package model

type Recipe struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	Ingredients  []string       `json:"ingredients"`
	Instructions []Instructions `json:"instructions"`
	Metadata     Metadata       `json:"metadata"`
	ThumbImg     string         `json:"thumbnail"`
}

type Instructions struct {
	RecipeID    string `json:"recipe_id"`
	StepNumber  int    `json:"step_number"`
	Description string `json:"description"`
}

type Metadata struct {
	PrepTime   string `json:"prep_time"`
	CookTime   string `json:"cook_time"`
	TotalTime  string `json:"total_time"`
	Servings   int    `json:"servings"`
	Difficulty string `json:"difficulty"`
}
