package models

import (
	"encoding/json"
	"slices"
	"strings"
)

type RecipeConfig struct {
	SplitItems []SplitItem `json:"splitItems"`
	Nodes      []Node      `json:"nodes"`
}

type SplitItem struct {
	Container Container `json:"container"`
	Item      Item      `json:"item"`
	Content   Content   `json:"content"`
}

type Container struct {
	Name string `json:"name"`
}

type Item struct {
	Name string `json:"name"`
}

type Content struct {
	Name string `json:"name"`
}

type Node struct {
	Node           string      `json:"node"`
	Name           string      `json:"name"`
	Attributes     []Attribute `json:"attributes,omitempty"`
	InsertTemplate string      `json:"insertTemplate,omitempty"`
	Placeholder    interface{} `json:"placeholder,omitempty"`
	Roles          []string    `json:"roles,omitempty"`
	Help           string      `json:"help,omitempty"`
}

type Attribute struct {
	Attribute string  `json:"attribute"`
	Name      string  `json:"name"`
	Help      string  `json:"help,omitempty"`
	Hidden    bool    `json:"hidden,omitempty"`
	ReadOnly  bool    `json:"readOnly,omitempty"`
	Values    []Value `json:"values,omitempty"`
}

type Value struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

func GetConfig(cats []Category) RecipeConfig {

	const config = `{
  "splitItems": [
    { "container": { "name": "ingredients" }, "item": { "name": "ingredient" }, "content": { "name": "name" } }
  ],
  "nodes": [
  {
    "node": "recipe",
    "name": "Recipe",
    "attributes": [
      { "attribute": "published", "name": "Published", "help": "Mark the recipe as published when it is ready to share." },
      { "attribute": "servings", "name": "Servings", "help": "Enter the number of people this recipe serves." },
      { "attribute": "preparation_time", "name": "Preparation time" },
      { "attribute": "id", "name": "Recipe ID", "hidden": true },
      { "attribute": "slug", "name": "URL name", "readOnly": true },
      { "attribute": "lang", "name": "Language", "namespaceURI": "http://www.w3.org/XML/1998/namespace" }
    ]
  },
  {
    "node": "image",
    "name": "Image"
  },
  {
    "node": "title",
    "name": "Title"
  },
  {
    "node": "cook",
    "name": "Cook"
  },
  {
    "node": "servings",
    "name": "Servings"
  },
  {
    "node": "preparation",
    "name": "Preparation"
  },
  {
    "node": "description",
    "name": "Description",
    "help": "Introduce the recipe using paragraphs or lists."
  },
  {
    "node": "ingredients",
    "name": "Ingredients",
    "help": "Add an ingredient for each item needed by the recipe."
  },
  {
    "node": "ingredient",
    "name": "Ingredient",
    "insertTemplate": "<ingredient><name/></ingredient>"
  },
  {
    "node": "amount",
    "name": "Amount",
    "placeholder": { "en": "e.g. 200 g", "nl": "bijv. 200 g" }
  },
  {
    "node": "name",
    "name": "Name",
    "placeholder": { "en": "e.g. Flour", "nl": "bijv. Bloem" }
  },
  {
    "node": "remark",
    "name": "Remark"
  },
  {
    "node": "preparation",
    "name": "Preparation"
  },
  {
    "node": "step",
    "name": "Step",
    "help": "Describe one preparation step.",
    "attributes": [{ "attribute": "duration", "name": "Duration (minutes)", "help": "Enter the duration in whole minutes." }]
  },
  {
    "node": "notes",
    "name": "Notes"
  },
  {
    "node": "note",
    "name": "Note"
  },
  {
    "node": "author",
    "name": "Author",
    "attributes": [{ "attribute": "id", "name": "Author ID" }]
  },
  {
    "node": "block",
    "name": "Block"
  },
  {
    "node": "inline",
    "name": "Inline"
  },
  {
    "node": "paragraph",
    "name": "Paragraph",
    "roles": ["paragraph"],
    "help": "Write text and use the formatting controls where appropriate."
  },
  {
    "node": "list",
    "name": "List",
    "roles": ["bulletList"]
  },
  {
    "node": "ordered-list",
    "name": "Ordered",
    "roles": ["orderedList"]
  },
  {
    "node": "item",
    "name": "Item",
    "roles": ["listItem"]
  },
  {
    "node": "emphasis",
    "name": "Emphasis",
    "roles": ["italic"]
  },
  {
    "node": "strong",
    "name": "Strong",
    "roles": ["bold"]
  },
  {
    "node": "underline",
    "name": "Underline",
    "roles": ["underline"]
  },
  {
    "node": "superscript",
    "name": "Superscript",
    "roles": ["superscript"]
  }
  ]
}
`

	decoder := json.NewDecoder(strings.NewReader(config))

	var rc RecipeConfig
	decoder.Decode(&rc)

	var values []Value
	for _, c := range cats {
		values = append(values, Value{Value: int(c.ID), Name: c.NameSingular})
	}

	// add category_id with category values
	rc.Nodes[0].Attributes = slices.Insert(rc.Nodes[0].Attributes, 1, Attribute{Attribute: "category_id", Name: "Category", Help: "Select the category for this recipe.", Values: values})

	return rc
}
