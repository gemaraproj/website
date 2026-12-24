// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/goccy/go-yaml"
	"github.com/spf13/cobra"
)

type Schema struct {
	Type        string                 `yaml:"type"`
	Description string                 `yaml:"description"`
	Properties  map[string]interface{} `yaml:"properties"`
	Required    []string               `yaml:"required"`
	AllOf       []interface{}          `yaml:"allOf"`
	Pattern     string                 `yaml:"pattern"`
	Format      string                 `yaml:"format"`
	Items       interface{}            `yaml:"items"`
	Ref         string                 `yaml:"$ref"`
	XStatus     string                 `yaml:"x-status"`
}

type NavPage struct {
	Title    string   `yaml:"title"`
	Filename string   `yaml:"filename"`
	Layer    int      `yaml:"layer"`
	Schemas  []string `yaml:"schemas"`
}

type NavConfig struct {
	Pages []NavPage `yaml:"pages"`
}

// layerModelChapters maps a page's model layer to its chapter page under /model/.
var layerModelChapters = map[int]string{
	1: "05.1-Layer-1",
	2: "05.2-Layer-2",
	3: "05.3-Layer-3",
	5: "07.2-Layer-5",
	6: "07.3-Layer-6",
	7: "07.4-Layer-7",
}

var openAPI2MDCmd = &cobra.Command{
	Use:   "openapi2md",
	Short: "Convert OpenAPI YAML to Markdown documentation",
	Long: `Convert OpenAPI 3.0.3 YAML specifications to Markdown documentation.
Supports three modes:
  - Navigation-based: Uses a nav.yml file to organize schemas into pages
  - Manifest-based: Uses a manifest.json to map CUE files to schemas
  - Roots-based: Uses a comma-separated list of root schema names`,
	RunE: runOpenAPI2MD,
}

var openAPI2MDFlags struct {
	inputFile    string
	outputDir    string
	manifestPath string
	navPath      string
	rootsFlag    string
}

func newOpenAPI2MDCmd() *cobra.Command {
	openAPI2MDCmd.Flags().StringVarP(&openAPI2MDFlags.inputFile, "input", "i", "openapi.yaml", "Input OpenAPI YAML file")
	openAPI2MDCmd.Flags().StringVarP(&openAPI2MDFlags.outputDir, "output", "o", "spec", "Output directory for markdown files")
	openAPI2MDCmd.Flags().StringVarP(&openAPI2MDFlags.manifestPath, "manifest", "m", "", "Path to schema-manifest.json for per-file mode")
	openAPI2MDCmd.Flags().StringVarP(&openAPI2MDFlags.navPath, "nav", "n", "", "Path to schema-nav.yml for nav-based mode")
	openAPI2MDCmd.Flags().StringVarP(&openAPI2MDFlags.rootsFlag, "roots", "r", "", "Comma-separated list of root schema names (used when -manifest and -nav are not set)")
	return openAPI2MDCmd
}

func runOpenAPI2MD(cmd *cobra.Command, args []string) error {
	if openAPI2MDFlags.navPath != "" {
		if err := convertFromNav(openAPI2MDFlags.inputFile, openAPI2MDFlags.outputDir, openAPI2MDFlags.navPath); err != nil {
			return err
		}
	} else if openAPI2MDFlags.manifestPath != "" {
		if err := convertPerFile(openAPI2MDFlags.inputFile, openAPI2MDFlags.outputDir, openAPI2MDFlags.manifestPath); err != nil {
			return err
		}
	} else {
		roots := splitRoots(openAPI2MDFlags.rootsFlag)
		if len(roots) == 0 {
			return fmt.Errorf("Error: -roots is required when -manifest and -nav are not set")
		}
		if err := convertOpenAPIToMarkdown(openAPI2MDFlags.inputFile, openAPI2MDFlags.outputDir, roots); err != nil {
			return err
		}
	}

	fmt.Printf("Markdown documentation generated successfully in %s/\n", openAPI2MDFlags.outputDir)
	return nil
}

func splitRoots(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func loadManifest(path string) (map[string][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	var m map[string][]string
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	return m, nil
}

func loadNavFile(path string) (*NavConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read nav file: %w", err)
	}
	var nav NavConfig
	if err := yaml.Unmarshal(data, &nav); err != nil {
		return nil, fmt.Errorf("parse nav file: %w", err)
	}
	return &nav, nil
}

func slugify(s string) string {
	var result strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			result.WriteRune(unicode.ToLower(r))
		} else if r == ' ' || r == '-' {
			result.WriteRune('-')
		}
	}
	return result.String()
}

// collectRefs walks raw OpenAPI schema data and records every $ref target.
func collectRefs(node interface{}, out map[string]bool) {
	switch v := node.(type) {
	case map[string]interface{}:
		for key, val := range v {
			if key == "$ref" {
				if s, ok := val.(string); ok {
					out[strings.TrimPrefix(s, "#/components/schemas/")] = true
				}
				continue
			}
			collectRefs(val, out)
		}
	case []interface{}:
		for _, item := range v {
			collectRefs(item, out)
		}
	}
}

// hasInlineMetadata reports whether a schema has a `metadata` property that
// lost its $ref: CUE embedding (`#Metadata & {type: ...}`) flattens the
// artifact types' metadata field into an inline object in the OpenAPI
// projection, so the reference to Metadata has to be recovered by name.
func hasInlineMetadata(schemaData interface{}) bool {
	m, ok := schemaData.(map[string]interface{})
	if !ok {
		return false
	}
	props, ok := m["properties"].(map[string]interface{})
	if !ok {
		return false
	}
	meta, ok := props["metadata"].(map[string]interface{})
	if !ok {
		return false
	}
	_, hasRef := meta["$ref"]
	return !hasRef
}

// buildReferencedBy inverts the $ref graph: for each schema, which other
// schemas reference it.
func buildReferencedBy(spec OpenAPISpec) map[string][]string {
	names := make([]string, 0, len(spec.Components.Schemas))
	for name := range spec.Components.Schemas {
		names = append(names, name)
	}
	sort.Strings(names)

	refBy := make(map[string][]string)
	for _, name := range names {
		if strings.HasPrefix(name, "_") {
			continue
		}
		refs := make(map[string]bool)
		collectRefs(spec.Components.Schemas[name], refs)
		if hasInlineMetadata(spec.Components.Schemas[name]) {
			refs["Metadata"] = true
		}
		for ref := range refs {
			if ref != name {
				refBy[ref] = append(refBy[ref], name)
			}
		}
	}
	return refBy
}

// typeLink renders a schema name, linked when its page is known.
func typeLink(name string, schemaToFile map[string]string) string {
	if file, ok := schemaToFile[name]; ok {
		return fmt.Sprintf("<a class=\"type-link\" href=\"%s#%s\">%s</a>", file, strings.ToLower(name), name)
	}
	return fmt.Sprintf("<span class=\"type-link\">%s</span>", name)
}

// referencedByStrip renders the "Referenced by" parent cross-links for a schema.
func referencedByStrip(name string, referencedBy map[string][]string, schemaToFile map[string]string) string {
	parents := referencedBy[name]
	if len(parents) == 0 {
		return ""
	}
	links := make([]string, 0, len(parents))
	for _, p := range parents {
		links = append(links, typeLink(p, schemaToFile))
	}
	return fmt.Sprintf("<div class=\"type-row schema-refs\">\n<span class=\"type-row-label\">Referenced by</span>\n<div class=\"type-list\">\n%s\n</div>\n</div>\n\n", strings.Join(links, "\n"))
}

// pageHead renders the header block for a nav page: a layer badge linking
// back to the model chapter, and jump links for the types on the page.
func pageHead(page NavPage) string {
	var parts []string
	if chapter, ok := layerModelChapters[page.Layer]; ok {
		parts = append(parts, fmt.Sprintf("<a class=\"layer-badge\" href=\"../model/%s.html\">Layer %d</a>", chapter, page.Layer))
	}
	if len(page.Schemas) > 1 {
		links := make([]string, 0, len(page.Schemas))
		for _, name := range page.Schemas {
			links = append(links, fmt.Sprintf("<a class=\"type-link\" href=\"#%s\">%s</a>", strings.ToLower(name), name))
		}
		parts = append(parts, fmt.Sprintf("<nav class=\"type-list\" aria-label=\"Types on this page\">\n%s\n</nav>", strings.Join(links, "\n")))
	}
	if len(parts) == 0 {
		return ""
	}
	return fmt.Sprintf("<div class=\"type-row schema-page-head\">\n%s\n</div>\n\n", strings.Join(parts, "\n"))
}

// writeTypeIndex emits an HTML fragment listing every type grouped by page,
// for injection into the schema section's index page.
func writeTypeIndex(nav *NavConfig, outputDir string) error {
	var buf strings.Builder
	buf.WriteString("<div class=\"type-index\">\n")
	for _, page := range nav.Pages {
		filename := page.Filename
		if filename == "" {
			filename = slugify(page.Title)
		}
		buf.WriteString("<section class=\"type-row\">\n")
		buf.WriteString(fmt.Sprintf("<div class=\"type-row-label\">\n<h3><a href=\"%s.html\">%s</a></h3>\n", filename, html.EscapeString(page.Title)))
		if _, ok := layerModelChapters[page.Layer]; ok {
			buf.WriteString(fmt.Sprintf("<span>Layer %d</span>\n", page.Layer))
		}
		buf.WriteString("</div>\n<div class=\"type-list\">\n")
		for _, name := range page.Schemas {
			buf.WriteString(fmt.Sprintf("<a class=\"type-link\" href=\"%s.html#%s\">%s</a>\n", filename, strings.ToLower(name), name))
		}
		buf.WriteString("</div>\n</section>\n")
	}
	buf.WriteString("</div>\n")

	outPath := filepath.Join(outputDir, "typeindex.md")
	if err := os.WriteFile(outPath, []byte(buf.String()), 0644); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}
	return nil
}

func convertFromNav(inputFile, outputDir, navPath string) error {
	// Load OpenAPI spec
	data, err := os.ReadFile(inputFile)
	if err != nil {
		return fmt.Errorf("failed to read OpenAPI file: %w", err)
	}
	var spec OpenAPISpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return fmt.Errorf("failed to parse OpenAPI YAML: %w", err)
	}

	// Load nav file
	nav, err := loadNavFile(navPath)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Build schema-to-filename map for generating links
	schemaToFile := make(map[string]string)
	for _, page := range nav.Pages {
		filename := page.Filename
		if filename == "" {
			filename = slugify(page.Title)
		}
		for _, schemaName := range page.Schemas {
			schemaToFile[schemaName] = filename
		}
	}

	// Every schema in the spec must be assigned to a page: without this
	// check, newly released types silently vanish from the docs.
	var uncovered []string
	for name := range spec.Components.Schemas {
		// Underscore-prefixed schemas are CUE-internal validation
		// constructs (e.g. _MappingStrict), not documented types.
		if strings.HasPrefix(name, "_") {
			continue
		}
		if _, ok := schemaToFile[name]; !ok {
			uncovered = append(uncovered, name)
		}
	}
	if len(uncovered) > 0 {
		sort.Strings(uncovered)
		return fmt.Errorf("spec schemas missing from %s: %s (add each to a page so it appears in the docs)",
			navPath, strings.Join(uncovered, ", "))
	}

	referencedBy := buildReferencedBy(spec)

	// For each page in nav
	for _, page := range nav.Pages {
		var sections []string

		// For each schema name listed in the page's schemas array
		for _, schemaName := range page.Schemas {
			// Look up schema in spec.Components.Schemas
			_, ok := spec.Components.Schemas[schemaName]
			if !ok {
				return fmt.Errorf("schema %q not found in OpenAPI spec (referenced in page %q)", schemaName, page.Title)
			}

			schema, err := resolveSchemaByName(schemaName, spec, make(map[string]bool))
			if err != nil {
				return fmt.Errorf("failed to resolve schema %q: %w", schemaName, err)
			}

			refStrip := referencedByStrip(schemaName, referencedBy, schemaToFile)
			if isAlias(schema) {
				sections = append(sections, generateAliasBlock(schemaName, schema, false, refStrip))
			} else {
				sections = append(sections, generateRootSection(schemaName, schema, spec, schemaToFile, refStrip))
			}
		}

		// Determine output filename
		filename := page.Filename
		if filename == "" {
			filename = slugify(page.Title)
		}

		content := pageHead(page) + strings.Join(sections, "---\n\n")

		// Write page buffer to {filename}.md
		outPath := filepath.Join(outputDir, filename+".md")
		if err := os.WriteFile(outPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("write %s: %w", outPath, err)
		}
	}

	return writeTypeIndex(nav, outputDir)
}

func convertPerFile(inputFile, outputDir, manifestPath string) error {
	manifest, err := loadManifest(manifestPath)
	if err != nil {
		return err
	}

	data, err := os.ReadFile(inputFile)
	if err != nil {
		return fmt.Errorf("failed to read OpenAPI file: %w", err)
	}
	var spec OpenAPISpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return fmt.Errorf("failed to parse OpenAPI YAML: %w", err)
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	fileOrder := make([]string, 0, len(manifest))
	for k := range manifest {
		fileOrder = append(fileOrder, k)
	}
	sort.Strings(fileOrder)

	// Empty map since we don't have nav file info in this mode
	schemaToFile := make(map[string]string)
	referencedBy := buildReferencedBy(spec)

	for _, cueFile := range fileOrder {
		schemaNames := manifest[cueFile]
		if len(schemaNames) == 0 {
			continue
		}
		base := strings.TrimSuffix(cueFile, ".cue")

		var sections []string

		for _, name := range schemaNames {
			_, ok := spec.Components.Schemas[name]
			if !ok {
				continue
			}
			schema, err := resolveSchemaByName(name, spec, make(map[string]bool))
			if err != nil {
				return fmt.Errorf("failed to resolve schema %q: %w", name, err)
			}
			refStrip := referencedByStrip(name, referencedBy, schemaToFile)
			if isAlias(schema) {
				sections = append(sections, generateAliasBlock(name, schema, false, refStrip))
			} else {
				sections = append(sections, generateRootSection(name, schema, spec, schemaToFile, refStrip))
			}
		}

		outPath := filepath.Join(outputDir, base+".md")
		if err := os.WriteFile(outPath, []byte(strings.Join(sections, "---\n\n")), 0644); err != nil {
			return fmt.Errorf("write %s: %w", outPath, err)
		}
	}

	return nil
}

func generateAliasBlock(name string, schema Schema, subheading bool, refStrip string) string {
	var buf strings.Builder
	level := "##"
	if subheading {
		level = "###"
	}
	buf.WriteString(fmt.Sprintf("%s `%s`\n\n", level, name))
	if status := getSchemaStatus(schema); status != "" {
		buf.WriteString(formatStatusBadge(status) + "\n\n")
	}
	if description := stripCUEProjectionNotes(schema.Description); description != "" {
		buf.WriteString(description + "\n\n")
	}
	buf.WriteString(refStrip)
	buf.WriteString(fmt.Sprintf("- **Type**: `%s`\n", schema.Type))
	if schema.Format != "" {
		buf.WriteString(fmt.Sprintf("- **Format**: `%s`\n", schema.Format))
	}
	if schema.Pattern != "" {
		buf.WriteString(fmt.Sprintf("- **Value**: `%s`\n", schema.Pattern))
	}
	buf.WriteString("\n")
	return buf.String()
}

func convertOpenAPIToMarkdown(inputFile, outputDir string, roots []string) error {
	data, err := os.ReadFile(inputFile)
	if err != nil {
		return fmt.Errorf("failed to read OpenAPI file: %w", err)
	}

	var spec OpenAPISpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return fmt.Errorf("failed to parse OpenAPI YAML: %w", err)
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	rootSet := make(map[string]bool)
	for _, r := range roots {
		rootSet[r] = true
	}

	// Resolve root schemas and fail if any are missing
	rootSchemas := make(map[string]Schema)
	for _, name := range roots {
		_, exists := spec.Components.Schemas[name]
		if !exists {
			return fmt.Errorf("root schema %q not found in OpenAPI spec", name)
		}
		s, err := resolveSchemaByName(name, spec, make(map[string]bool))
		if err != nil {
			return fmt.Errorf("failed to parse root schema %q: %w", name, err)
		}
		rootSchemas[name] = s
	}

	// Collect aliases (exclude all roots)
	var aliasTypes []string
	for schemaName := range spec.Components.Schemas {
		if rootSet[schemaName] {
			continue
		}
		schema, err := resolveSchemaByName(schemaName, spec, make(map[string]bool))
		if err != nil {
			continue
		}
		if isAlias(schema) {
			aliasTypes = append(aliasTypes, schemaName)
		}
	}
	sort.Strings(aliasTypes)

	title := spec.Info.Title
	if title == "" {
		title = "Schema"
	}
	version := spec.Info.Version
	if version == "" {
		version = "unknown"
	}

	var buf strings.Builder
	// Empty map since we don't have nav file info in this mode
	schemaToFile := make(map[string]string)
	referencedBy := buildReferencedBy(spec)

	// H1 and optional intro
	buf.WriteString(fmt.Sprintf("# %s _(%s)_\n\n", title, version))
	if spec.Info.Description != "" {
		buf.WriteString(spec.Info.Description + "\n\n")
	}

	// Table of Contents
	buf.WriteString("**Table of Contents**\n\n")
	buf.WriteString("* \n")
	buf.WriteString("{:toc}\n\n")
	buf.WriteString("---\n\n")

	// One major section per root
	for _, name := range roots {
		schema := rootSchemas[name]
		buf.WriteString(generateRootSection(name, schema, spec, schemaToFile, referencedByStrip(name, referencedBy, schemaToFile)))
	}

	// Aliases section
	if len(aliasTypes) > 0 {
		buf.WriteString("\n## Aliases\n\n")
		buf.WriteString("The following aliases are used throughout the schema for consistency.\n\n")

		for _, name := range aliasTypes {
			schema, err := resolveSchemaByName(name, spec, make(map[string]bool))
			if err != nil {
				continue
			}
			buf.WriteString(generateAliasBlock(name, schema, true, referencedByStrip(name, referencedBy, schemaToFile)))
		}
	}

	outputPath := filepath.Join(outputDir, "schema.md")
	if err := os.WriteFile(outputPath, []byte(buf.String()), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", outputPath, err)
	}

	return nil
}

func isAlias(schema Schema) bool {
	// Aliases are anything that is NOT an object with properties
	// This includes: string types (with or without patterns), boolean, and simple object types
	return schema.Properties == nil
}

func parseSchema(data interface{}) (Schema, error) {
	schemaBytes, err := yaml.Marshal(data)
	if err != nil {
		return Schema{}, err
	}
	var schema Schema
	if err := yaml.Unmarshal(schemaBytes, &schema); err != nil {
		return Schema{}, err
	}
	return schema, nil
}

func resolveSchemaByName(name string, spec OpenAPISpec, active map[string]bool) (Schema, error) {
	if active[name] {
		return Schema{}, nil
	}
	data, exists := spec.Components.Schemas[name]
	if !exists {
		return Schema{}, fmt.Errorf("schema not found: %s", name)
	}
	active[name] = true
	defer delete(active, name)
	schema, err := parseSchema(data)
	if err != nil {
		return Schema{}, fmt.Errorf("failed to parse schema %s: %w", name, err)
	}
	return resolveSchemaComposition(schema, spec, active)
}

func resolveSchemaComposition(schema Schema, spec OpenAPISpec, active map[string]bool) (Schema, error) {
	resolved := Schema{}
	for _, item := range schema.AllOf {
		part, err := parseSchema(item)
		if err != nil {
			return Schema{}, fmt.Errorf("failed to parse allOf schema: %w", err)
		}
		if part.Ref != "" {
			if !strings.HasPrefix(part.Ref, "#/components/schemas/") {
				return Schema{}, fmt.Errorf("invalid ref format: %s", part.Ref)
			}
			name := strings.TrimPrefix(part.Ref, "#/components/schemas/")
			part, err = resolveSchemaByName(name, spec, active)
			if err != nil {
				return Schema{}, err
			}
		} else {
			part, err = resolveSchemaComposition(part, spec, active)
			if err != nil {
				return Schema{}, err
			}
		}
		mergeSchemas(&resolved, part)
	}
	mergeSchemas(&resolved, schema)
	resolved.AllOf = nil
	return resolved, nil
}

func mergeSchemas(target *Schema, source Schema) {
	if source.Type != "" {
		target.Type = source.Type
	}
	if source.Description != "" {
		target.Description = source.Description
	}
	if source.Pattern != "" {
		target.Pattern = source.Pattern
	}
	if source.Format != "" {
		target.Format = source.Format
	}
	if source.Ref != "" {
		target.Ref = source.Ref
	}
	if source.Items != nil {
		target.Items = source.Items
	}
	if source.XStatus != "" {
		target.XStatus = source.XStatus
	}
	if source.Properties != nil {
		if target.Properties == nil {
			target.Properties = make(map[string]interface{})
		}
		for name, property := range source.Properties {
			target.Properties[name] = property
		}
	}
	seen := make(map[string]bool, len(target.Required))
	for _, name := range target.Required {
		seen[name] = true
	}
	for _, name := range source.Required {
		if !seen[name] {
			target.Required = append(target.Required, name)
			seen[name] = true
		}
	}
}

func resolveSchemaRef(ref string, spec OpenAPISpec) (*Schema, error) {
	if !strings.HasPrefix(ref, "#/components/schemas/") {
		return nil, fmt.Errorf("invalid ref format: %s", ref)
	}

	schemaName := strings.TrimPrefix(ref, "#/components/schemas/")
	schema, err := resolveSchemaByName(schemaName, spec, make(map[string]bool))
	if err != nil {
		return nil, err
	}
	return &schema, nil
}

// getSchemaStatus extracts the gemara-status extension value from a schema.
func getSchemaStatus(schema Schema) string {
	if schema.XStatus != "" {
		return schema.XStatus
	}
	return ""
}

// formatStatusBadge returns a markdown badge for the status.
func formatStatusBadge(status string) string {
	switch status {
	case "experimental":
		return "<span class=\"badge badge-experimental\">Experimental</span>"
	case "stable":
		return "<span class=\"badge badge-stable\">Stable</span>"
	case "deprecated":
		return "<span class=\"badge badge-deprecated\">Deprecated</span>"
	default:
		return ""
	}
}

func stripCUEProjectionNotes(description string) string {
	const marker = "(Enforced by the CUE schema; not by this OpenAPI projection.)"
	return strings.TrimSpace(strings.ReplaceAll(description, marker, ""))
}

// formatFieldType returns the type string for a field with markdown links for custom types
func formatFieldType(fieldSchema Schema, spec OpenAPISpec, schemaToFile map[string]string) string {
	if fieldSchema.Ref != "" {
		refType := strings.TrimPrefix(fieldSchema.Ref, "#/components/schemas/")
		// Check if this is a custom type that should be linked
		if filename, exists := schemaToFile[refType]; exists {
			// Create markdown link: [TypeName](filename#typename) - no .md extension for Jekyll
			anchor := strings.ToLower(refType)
			return fmt.Sprintf("[%s](%s#%s)", refType, filename, anchor)
		}
		// Return just the type name if not found in schema map
		return refType
	}

	if fieldSchema.Type != "" {
		typeStr := fieldSchema.Type

		// Handle array items - format as array[Type]
		if fieldSchema.Type == "array" && fieldSchema.Items != nil {
			itemsBytes, _ := yaml.Marshal(fieldSchema.Items)
			var itemsSchema Schema
			if err := yaml.Unmarshal(itemsBytes, &itemsSchema); err == nil {
				if len(itemsSchema.AllOf) > 0 {
					firstPart, _ := parseSchema(itemsSchema.AllOf[0])
					resolvedItems, resolveErr := resolveSchemaComposition(itemsSchema, spec, make(map[string]bool))
					if resolveErr == nil {
						if firstPart.Ref != "" {
							resolvedItems.Ref = firstPart.Ref
						}
						itemsSchema = resolvedItems
					}
				}
				var itemType string
				var itemTypeLink string
				if itemsSchema.Ref != "" {
					refType := strings.TrimPrefix(itemsSchema.Ref, "#/components/schemas/")
					// Check if this is a custom type that should be linked
					if filename, exists := schemaToFile[refType]; exists {
						anchor := strings.ToLower(refType)
						itemTypeLink = fmt.Sprintf("[%s](%s#%s)", refType, filename, anchor)
					} else {
						itemTypeLink = refType
					}
					itemType = itemTypeLink
				} else if itemsSchema.Type != "" {
					itemType = itemsSchema.Type
				}
				if itemType != "" {
					typeStr = fmt.Sprintf("array[%s]", itemType)
				}
			}
		}

		return typeStr
	}

	return ""
}

// tableCell sanitizes text for use inside a one-line markdown table cell.
func tableCell(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.ReplaceAll(s, "|", "\\|")
}

func generateRootSection(rootName string, schema Schema, spec OpenAPISpec, schemaToFile map[string]string, refStrip string) string {
	var buf strings.Builder

	buf.WriteString(fmt.Sprintf("## `%s`\n\n", rootName))
	if status := getSchemaStatus(schema); status != "" {
		buf.WriteString(formatStatusBadge(status) + "\n\n")
	}
	if description := stripCUEProjectionNotes(schema.Description); description != "" {
		buf.WriteString(description + "\n\n")
	}
	buf.WriteString(refStrip)

	if schema.Properties != nil {
		propNames := make([]string, 0, len(schema.Properties))
		for propName := range schema.Properties {
			propNames = append(propNames, propName)
		}
		sort.Strings(propNames)

		// Output all fields in order (required first, then optional)
		// Sort by required status, then by name
		type fieldInfo struct {
			name     string
			schema   Schema
			required bool
		}
		var fields []fieldInfo

		for _, propName := range propNames {
			// Underscore-prefixed properties are CUE-internal validation
			// constraints (e.g. _uniqueTermIds), not document fields.
			if strings.HasPrefix(propName, "_") {
				continue
			}
			isRequired := false
			for _, req := range schema.Required {
				if req == propName {
					isRequired = true
					break
				}
			}

			propData := schema.Properties[propName]
			propBytes, _ := yaml.Marshal(propData)
			var prop Schema
			if err := yaml.Unmarshal(propBytes, &prop); err != nil {
				continue
			}
			resolvedProp, err := resolveSchemaComposition(prop, spec, make(map[string]bool))
			if err != nil {
				continue
			}
			// Preserve the first allOf $ref for type display so
			// fields like AssessmentFinding.log render as the
			// linked type name rather than bare "object".
			if len(prop.AllOf) > 0 && resolvedProp.Ref == "" {
				firstPart, _ := parseSchema(prop.AllOf[0])
				if firstPart.Ref != "" {
					resolvedProp.Ref = firstPart.Ref
				}
			}
			prop = resolvedProp
			fields = append(fields, fieldInfo{
				name:     propName,
				schema:   prop,
				required: isRequired,
			})
		}

		// Sort: required first, then by name
		sort.Slice(fields, func(i, j int) bool {
			if fields[i].required != fields[j].required {
				return fields[i].required // required fields come first
			}
			return fields[i].name < fields[j].name
		})

		if len(fields) > 0 {
			buf.WriteString("| Field | Type | Description |\n")
			buf.WriteString("|:------|:-----|:------------|\n")
		}

		for _, field := range fields {
			typeStr := formatFieldType(field.schema, spec, schemaToFile)
			description := field.schema.Description
			if field.schema.Ref != "" && description == "" {
				if refSchema, err := resolveSchemaRef(field.schema.Ref, spec); err == nil {
					description = refSchema.Description
				}
			}

			// CUE embedding flattens each artifact's metadata field into an
			// inline object; restore the link to Metadata by name.
			if field.name == "metadata" && field.schema.Ref == "" && field.schema.Type == "object" {
				if filename, exists := schemaToFile["Metadata"]; exists {
					typeStr = fmt.Sprintf("[Metadata](%s#metadata)", filename)
				} else {
					typeStr = "Metadata"
				}
				if description == "" {
					if metaSchema, err := resolveSchemaRef("#/components/schemas/Metadata", spec); err == nil {
						description = metaSchema.Description
					}
				}
			}

			nameCell := fmt.Sprintf("`%s`", field.name)
			if field.required {
				nameCell += " <span class=\"req\">required</span>"
			}
			buf.WriteString(fmt.Sprintf("| %s | %s | %s |\n", nameCell, tableCell(typeStr), tableCell(stripCUEProjectionNotes(description))))
		}
		if len(fields) > 0 {
			buf.WriteString("{: .schema-fields}\n\n")
		}
	}

	return buf.String()
}
