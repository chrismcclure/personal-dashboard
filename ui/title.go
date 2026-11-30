package ui

// ProductName is the user-facing application name.
const ProductName = "Eventually™"

// Tagline sits under the product name on the homepage.
const Tagline = "Tracking things until they actually happen."

// DocumentTitle is the browser title. The homepage uses the product name alone.
// Implements: UI-015
// Spec: docs/specs/dashboard-design.md
func DocumentTitle(page string) string {
	if page == "" || page == ProductName {
		return ProductName
	}
	return page + " | " + ProductName
}
