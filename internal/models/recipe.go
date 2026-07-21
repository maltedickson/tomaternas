package models

import (
	"slices"
	"time"
)

const (
	TagVegetarian = "Vegetarisk"
	TagVegan      = "Vegansk"
	TagMilkFree   = "Mjölkfri"
)

var AllowedMealTypes = []string{"Frukost", "Förrätt", "Huvudrätt", "Tillbehör", "Fika/efterrätt", "Dryck"}
var AllowedDietaryTags = []string{TagVegan, TagVegetarian, "Glutenfri", TagMilkFree}
var AllowedOtherTags = []string{"Festlig", "Matlåda", "Storkok"}

type Recipe struct {
	ID        int
	OwnerID   int
	CreatedAt time.Time
	UpdatedAt time.Time
	RecipeData
}

type RecipeData struct {
	Title              string
	Description        string
	IngredientSections []IngredientSection
	Instructions       string
	Servings           string
	PrepTimeSeconds    int
	PrepInstructions   string
	CookTimeSeconds    int
	MealTypes          []string
	DietaryTags        []string
	OtherTags          []string
}

type IngredientSection struct {
	Heading     string
	Ingredients []Ingredient
}

type Ingredient struct {
	Name   string
	Amount string
}

type RecipeOverview struct {
	ID              int
	Title           string
	PrepTimeSeconds int
	CookTimeSeconds int
	MealTypes       []string
	DietaryTags     []string
	OtherTags       []string
	OwnerID         int
	CreatedAt       time.Time
	UpdatedAt       time.Time
	AvgRating       float64
}

func (recipeOverview RecipeOverview) IsVegetarian() bool {
	return slices.Contains(recipeOverview.DietaryTags, TagVegetarian)
}

type RecipeValidationError struct {
	ImageMissing                             bool
	ImageContentTypeNotJpegOrPng             bool
	TitleEmpty                               bool
	MealTypesHaveInvalidValues               bool
	MealTypesHaveDuplicates                  bool
	MealTypesEmpty                           bool
	DietaryTagsHaveInvalidValues             bool
	DietaryTagsHaveDuplicates                bool
	DietaryTagsContainVeganButNotVegetarian  bool
	DietaryTagsContainVeganButNotMilkFree    bool
	OtherTagsHaveInvalidValues               bool
	OtherTagsHaveDuplicates                  bool
	PrepTimeNegative                         bool
	PrepTimePositiveAndPrepInstructionsEmpty bool
	CookTimeNotPositive                      bool
	ServingsEmpty                            bool
	NonFirstIngredientSectionHeadingEmpty    bool
	IngredientNameEmpty                      bool
	IngredientSectionEmpty                   bool
	IngredientSectionsEmpty                  bool
	InstructionsEmpty                        bool
}

func (vErr RecipeValidationError) Error() string {
	return "recipe validation failed"
}

func (result *RecipeValidationError) HasErrors() bool {
	return *result != (RecipeValidationError{})
}
