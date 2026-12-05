// Package buildassets marks a whole library as build-time code: code that only runs while sitec builds the site
// (stylesheets, icon geometry, image variants) and never enters a shipped module — not the page, not the edge,
// not a Web Worker.
//
// The package is empty on purpose. A build-time library imports it once, blank, in any file:
//
//	// widgetstyle/doc.go
//	package widgetstyle
//
//	import _ "webtyp.com/buildassets"
//
// sitec refuses a shipped module whose graph reaches webtyp.com/buildassets and names the chain of imports, the same
// way it refuses a page that reaches a backend/ package (BUILD_DESTINATIONS D34). Code of one package that runs at
// build time does not import this marker: it lives in that package's buildassets/ folder, which carries the same
// element in its path.
package buildassets
