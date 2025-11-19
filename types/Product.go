package types

type Product struct {
	Id            string  `dynamodbav:"id" json:"id"`
	Title         string  `dynamodbav:"title" json:"title"`
	Description   string  `dynamodbav:"description" json:"description"`
	Price         float64 `dynamodbav:"price" json:"price"`
	OriginalPrice float64 `dynamodbav:"originalPrice" json:"originalPrice"`
	Duration      string  `dynamodbav:"duration" json:"duration"`
	Questions     int     `dynamodbav:"questions" json:"questions"`
	Difficulty    string  `dynamodbav:"difficulty" json:"difficulty"`
	Rating        float64 `dynamodbav:"rating" json:"rating"`
	Badge         string  `dynamodbav:"badge" json:"badge"`
}

type ProductList struct {
	Products []Product `json:"courses"`
	Next     *string   `json:"next,omitempty"`
}
