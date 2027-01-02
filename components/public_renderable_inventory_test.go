package components_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/araihu/goshtoso/components"
	"github.com/araihu/goshtoso/components/themeeditor"
	"github.com/araihu/goshtoso/components/themeplayground"
	"github.com/stretchr/testify/require"
)

func TestPublicRenderableInventoryMatchesAllKinds(t *testing.T) {
	got := make([]components.Kind, 0, 94)
	for _, inventory := range publicRenderableInventories() {
		for want, value := range inventory {
			require.Equal(t, want, value.Kind())
			got = append(got, value.Kind())
		}
	}

	require.ElementsMatch(t, components.AllKinds(), got)
	require.Len(t, got, 94)
	require.Len(t, got, len(components.AllKinds()))
}

func TestPublicFunctionSurfaceMatchesContract(t *testing.T) {
	allowedFunctions := map[string]struct{}{
		"components.AllKinds":             {},
		"themeeditor.ThemeEditor":         {},
		"themeeditor.ContrastAdvisory":    {},
		"themeplayground.ThemePlayground": {},
		"themeplayground.Frame":           {},

		"accordion.Accordion":             {},
		"actiongroup.ActionGroup":         {},
		"alert.Alert":                     {},
		"appshell.AppShell":               {},
		"avatar.Avatar":                   {},
		"avatar.AvatarStack":              {},
		"badge.Badge":                     {},
		"badge.NotificationBadge":         {},
		"badge.NotificationDot":           {},
		"badge.AnimatingDot":              {},
		"banner.Banner":                   {},
		"banner.CookieBanner":             {},
		"breadcrumbs.Breadcrumbs":         {},
		"button.Button":                   {},
		"card.Card":                       {},
		"carousel.Carousel":               {},
		"mediaviewer.MediaViewer":         {},
		"mediaviewer.MediaGallery":        {},
		"mediaviewport.MediaViewport":     {},
		"mediaviewport.MediaControls":     {},
		"carousel.CardCarousel":           {},
		"chatbubble.ChatBubble":           {},
		"chatbubble.TypingIndicator":      {},
		"checkbox.Checkbox":               {},
		"checkbox.CheckboxGroup":          {},
		"diff.Diff":                       {},
		"diff.RowsFromText":               {},
		"codeblock.CodeBlock":             {},
		"inlinecode.InlineCode":           {},
		"inlinecode.WithRootAttrs":        {},
		"inlinecode.WithRootClass":        {},
		"combobox.Combobox":               {},
		"drawer.Drawer":                   {},
		"dropdown.Dropdown":               {},
		"popover.Popover":                 {},
		"splitbutton.SplitButton":         {},
		"emptystate.EmptyState":           {},
		"fileinput.FileInput":             {},
		"form.Form":                       {},
		"form.Section":                    {},
		"form.CollapsibleSection":         {},
		"form.FlipSection":                {},
		"form.SubSection":                 {},
		"form.FieldGroup":                 {},
		"form.FormErrors":                 {},
		"head.Dependencies":               {},
		"head.DependenciesMinimal":        {},
		"head.Metadata":                   {},
		"head.WithComboboxURL":            {},
		"head.WithActionGroupURL":         {},
		"head.WithDependencyCDNURL":       {},
		"head.WithDependencyIntegrity":    {},
		"head.WithDependencyLocalURL":     {},
		"head.WithLoaderURL":              {},
		"head.WithLocalRuntime":           {},
		"head.WithRuntimeManifest":        {},
		"head.WithStylesheetOnly":         {},
		"head.WithStylesheetURL":          {},
		"head.WithoutDependency":          {},
		"head.WithoutLocalFallback":       {},
		"icon.Icon":                       {},
		"kbd.Kbd":                         {},
		"link.Link":                       {},
		"modal.Dialog":                    {},
		"modal.Modal":                     {},
		"modal.AlertDialog":               {},
		"navbar.Navbar":                   {},
		"navbar.SecondaryRow":             {},
		"pagination.Pagination":           {},
		"layout.Container":                {},
		"panel.Panel":                     {},
		"pageheader.PageHeader":           {},
		"palette.Palette":                 {},
		"radio.Radio":                     {},
		"radio.RadioBar":                  {},
		"radio.RadioGroup":                {},
		"range.Range":                     {},
		"rating.Rating":                   {},
		"rating.RatingDisplay":            {},
		"schemaform.Fields":               {},
		"schematree.SchemaTree":           {},
		"scrollregion.ScrollRegion":       {},
		"search.Search":                   {},
		"search.SearchField":              {},
		"search.SearchModal":              {},
		"select.Select":                   {},
		"sidebar.Sidebar":                 {},
		"sidebar.Overlay":                 {},
		"skeleton.Skeleton":               {},
		"spinner.Spinner":                 {},
		"steps.Steps":                     {},
		"structuredinput.StructuredInput": {},
		"table.Table":                     {},
		"table.TableHeadContent":          {},
		"table.TableRows":                 {},
		"table.TableRow":                  {},
		"table.TablePaginationNav":        {},
		"table.ImageCell":                 {},
		"tabs.Tabs":                       {},
		"tagslist.TagsList":               {},
		"textarea.Textarea":               {},
		"textarea.TextareaWithActions":    {},
		"textinput.TextInput":             {},
		"toast.ToastContainer":            {},
		"toast.Toast":                     {},
		"toast.MessageToast":              {},
		"toast.OOBToast":                  {},
		"toast.OOBMessageToast":           {},
		"toggle.Toggle":                   {},
		"toolbar.Toolbar":                 {},
		"tooltip.Tooltip":                 {},
		"tooltip.Help":                    {},
		"tooltip.WithPortal":              {},

		"button.WithTone":        {},
		"button.WithAppearance":  {},
		"button.WithSize":        {},
		"button.WithType":        {},
		"button.Disabled":        {},
		"button.WithID":          {},
		"button.WithRootClass":   {},
		"button.WithAttrs":       {},
		"button.WithHTMX":        {},
		"button.WithAlpine":      {},
		"button.WithLoadingText": {},

		"link.WithTarget":       {},
		"link.WithRel":          {},
		"link.WithRole":         {},
		"link.WithID":           {},
		"link.WithAppearance":   {},
		"link.WithSize":         {},
		"link.WithIcon":         {},
		"link.WithIconPosition": {},
		"link.WithRootClass":    {},
		"link.WithAttrs":        {},

		"kbd.WithLabel":     {},
		"kbd.WithSize":      {},
		"kbd.WithIcon":      {},
		"kbd.WithRootClass": {},
		"kbd.WithAttrs":     {},

		"tooltip.WithDescription":  {},
		"tooltip.WithPosition":     {},
		"tooltip.WithActivation":   {},
		"tooltip.WithTriggerLabel": {},
		"tooltip.WithTrigger":      {},

		"avatar.GetInitials":                  {},
		"codeblock.Render":                    {},
		"combobox.Handler":                    {},
		"schemaform.FlattenAllowList":         {},
		"schemaform.Walk":                     {},
		"schemaform.FallbackFromDefaults":     {},
		"schemaform.PruneDisabled":            {},
		"schemaform.HasOnlySimpleScalars":     {},
		"form/validation.Handle":              {},
		"form/validation.IsFieldValidation":   {},
		"form/validation.RenderFieldResponse": {},
	}

	allowedMethods := map[string]struct{}{
		"layout.Instance.WithContentDrag":                {},
		"layout.Instance.WithExpressions":                {},
		"layout.ValidationError.Error":                   {},
		"schematree.Instance.WithExpressions":            {},
		"mediaviewer.Instance.WithExpressions":           {},
		"mediaviewer.GalleryInstance.WithExpressions":    {},
		"mediaviewport.Instance.WithExpressions":         {},
		"mediaviewport.ControlsInstance.WithExpressions": {},
		"modal.DialogInstance.WithExpressions":           {},
		"appshell.Instance.WithExpressions":              {},
		"avatar.Instance.WithExpressions":                {},
		"avatar.StackInstance.WithExpressions":           {},
		"emptystate.Instance.WithExpressions":            {},

		"actiongroup.Instance.WithExpressions":               {},
		"alert.Instance.WithExpressions":                     {},
		"badge.AnimatingDotInstance.WithExpressions":         {},
		"badge.Instance.WithExpressions":                     {},
		"badge.NotificationBadgeInstance.WithExpressions":    {},
		"banner.CookieBannerInstance.WithExpressions":        {},
		"banner.Instance.WithExpressions":                    {},
		"breadcrumbs.Instance.WithExpressions":               {},
		"carousel.CardCarouselInstance.WithExpressions":      {},
		"carousel.Instance.WithExpressions":                  {},
		"chatbubble.Instance.WithExpressions":                {},
		"chatbubble.TypingIndicatorInstance.WithExpressions": {},
		"diff.Instance.WithExpressions":                      {},
		"codeblock.Instance.WithExpressions":                 {},
		"combobox.Instance.WithExpressions":                  {},
		"drawer.Instance.WithExpressions":                    {},
		"dropdown.Instance.WithExpressions":                  {},
		"fileinput.Instance.WithExpressions":                 {},
		"form.CollapsibleSectionInstance.WithExpressions":    {},
		"form.FieldGroupInstance.WithExpressions":            {},
		"form.FlipSectionInstance.WithExpressions":           {},
		"form.FormErrorsInstance.WithExpressions":            {},
		"form.Instance.WithExpressions":                      {},
		"form.SectionInstance.WithExpressions":               {},
		"form.SubSectionInstance.WithExpressions":            {},
		"modal.AlertDialogInstance.WithExpressions":          {},
		"modal.Instance.WithExpressions":                     {},
		"navbar.Instance.WithExpressions":                    {},
		"pagination.Instance.WithExpressions":                {},
		"palette.Instance.WithExpressions":                   {},
		"popover.Instance.WithExpressions":                   {},
		"rating.DisplayInstance.WithExpressions":             {},
		"rating.Instance.WithExpressions":                    {},
		"schemaform.Instance.WithExpressions":                {},
		"search.FieldInstance.WithExpressions":               {},
		"search.Instance.WithExpressions":                    {},
		"search.ModalInstance.WithExpressions":               {},
		"select.Instance.WithExpressions":                    {},
		"sidebar.Instance.WithExpressions":                   {},
		"sidebar.OverlayInstance.WithExpressions":            {},
		"skeleton.Instance.WithExpressions":                  {},
		"splitbutton.Instance.WithExpressions":               {},
		"steps.Instance.WithExpressions":                     {},
		"structuredinput.Instance.WithExpressions":           {},
		"table.ImageCellInstance.WithExpressions":            {},
		"table.Instance.WithExpressions":                     {},
		"table.TableHeadContentInstance.WithExpressions":     {},
		"table.TablePaginationNavInstance.WithExpressions":   {},
		"table.TableRowInstance.WithExpressions":             {},
		"table.TableRowsInstance.WithExpressions":            {},
		"tabs.Instance.WithExpressions":                      {},
		"tagslist.Instance.WithExpressions":                  {},
		"textarea.Instance.WithExpressions":                  {},
		"textarea.WithActionsInstance.WithExpressions":       {},
		"textinput.Instance.WithExpressions":                 {},
		"toast.ContainerInstance.WithExpressions":            {},
		"toast.Instance.WithExpressions":                     {},
		"toast.MessageInstance.WithExpressions":              {},
		"toast.OOBInstance.WithExpressions":                  {},
		"toast.OOBMessageInstance.WithExpressions":           {},
		"toolbar.Instance.WithExpressions":                   {},
		"tooltip.Instance.WithExpressions":                   {},

		"modal.DialogInstance.Kind":              {},
		"modal.DialogInstance.Render":            {},
		"head.metadataComponent.Render":          {},
		"themeeditor.Config.PresetOptions":       {},
		"combobox.Config.Validate":               {},
		"combobox.Config.InitialState":           {},
		"combobox.comboHandler.ServeHTTP":        {},
		"form.FieldGroupConfig.FocusTargetID":    {},
		"pagination.Config.HasPrevious":          {},
		"pagination.Config.HasNext":              {},
		"pagination.Config.PreviousPage":         {},
		"pagination.Config.NextPage":             {},
		"pagination.Config.PageURL":              {},
		"pagination.Config.Pages":                {},
		"search.Item.SearchText":                 {},
		"search.Item.NormalizedMethod":           {},
		"search.Item.SafeHref":                   {},
		"navbar.Config.Validate":                 {},
		"navbar.SecondaryConfig.Validate":        {},
		"navbar.ValidationError.Error":           {},
		"table.Config.IsSortedBy":                {},
		"table.Config.NextSortDir":               {},
		"table.Config.SortURL":                   {},
		"table.Config.PageURL":                   {},
		"table.Config.NextPageURL":               {},
		"table.Config.TbodyID":                   {},
		"table.Config.TheadID":                   {},
		"table.Config.PaginationID":              {},
		"form/validation.FormDef.Bind":           {},
		"form/validation.FormDef.Dependents":     {},
		"form/validation.FormDef.PopulateValues": {},
	}

	gotFunctions, gotMethods := exportedGoFunctions(t)
	allowedComponentMethods := allowedRenderableMethods(t)

	unexpected := unexpectedPublicSurface(
		gotFunctions,
		gotMethods,
		allowedFunctions,
		allowedMethods,
		allowedComponentMethods,
	)
	require.Empty(t, unexpected, "unexpected exported component functions or methods")

	var missing []string
	for name := range allowedFunctions {
		if _, ok := gotFunctions[name]; !ok {
			missing = append(missing, name)
		}
	}
	for name := range allowedMethods {
		if _, ok := gotMethods[name]; !ok {
			missing = append(missing, name)
		}
	}
	for name := range allowedComponentMethods {
		if _, ok := gotMethods[name]; !ok {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	require.Empty(t, missing, "contracted public component functions or methods disappeared")
}

func TestExportedGoFunctionsIncludesGeneratedTemplDeclarations(t *testing.T) {
	root := t.TempDir()
	writeGoFixture(t, root, "avatar/avatar_templ.go", `package avatar

func UserIcon() {}
`)

	functions, _, err := exportedGoFunctionsFromDir(root)
	require.NoError(t, err)
	require.Contains(t, functions, "avatar.UserIcon")
}

func TestExportedGoFunctionsIncludesPlatformSpecificDeclarations(t *testing.T) {
	root := t.TempDir()
	writeGoFixture(t, root, "avatar/helper_windows.go", `//go:build windows

package avatar

func WindowsOnlyHelper() {}
`)

	functions, _, err := exportedGoFunctionsFromDir(root)
	require.NoError(t, err)
	require.Contains(t, functions, "avatar.WindowsOnlyHelper")
}

func TestPublicSurfaceRejectsKindAndRenderOnNonInventoryReceiver(t *testing.T) {
	root := t.TempDir()
	writeGoFixture(t, root, "fake/component.go", `package fake

type Helper struct{}

func (Helper) Kind() {}
func (Helper) Render() {}
`)

	_, methods, err := exportedGoFunctionsFromDir(root)
	require.NoError(t, err)

	unexpected := unexpectedPublicSurface(
		nil,
		methods,
		nil,
		nil,
		map[string]struct{}{},
	)

	require.ElementsMatch(t, []string{"fake.Helper.Kind", "fake.Helper.Render"}, unexpected)
}

func TestExportedGoFunctionsHandlesGenericReceivers(t *testing.T) {
	root := t.TempDir()
	writeGoFixture(t, root, "generic/helpers.go", `package generic

type Box[T any] struct{}
type Pair[A, B any] struct{}

func (Box[T]) Kind() {}
func (*Pair[A, B]) Render() {}
`)

	_, methods, err := exportedGoFunctionsFromDir(root)
	require.NoError(t, err)
	require.Contains(t, methods, "generic.Box.Kind")
	require.Contains(t, methods, "generic.Pair.Render")
}

func TestExportedGoFunctionsRejectsUnrecognizedReceiver(t *testing.T) {
	root := t.TempDir()
	writeGoFixture(t, root, "invalid/helper.go", `package invalid

import "time"

func (time.Time) HiddenExport() {}
`)

	_, _, err := exportedGoFunctionsFromDir(root)
	require.Error(t, err)
}

func unexpectedPublicSurface(
	gotFunctions map[string]string,
	gotMethods map[string]string,
	allowedFunctions map[string]struct{},
	allowedMethods map[string]struct{},
	allowedComponentMethods map[string]struct{},
) []string {
	var unexpected []string
	for name := range gotFunctions {
		if _, ok := allowedFunctions[name]; !ok {
			unexpected = append(unexpected, name)
		}
	}
	for name := range gotMethods {
		if _, ok := allowedMethods[name]; ok {
			continue
		}
		if _, ok := allowedComponentMethods[name]; ok {
			continue
		}
		unexpected = append(unexpected, name)
	}
	sort.Strings(unexpected)
	return unexpected
}

func publicRenderableInventories() []map[components.Kind]components.Component {
	return []map[components.Kind]components.Component{
		{components.KindThemeEditor: themeeditor.ThemeEditor(themeeditor.Config{}), components.KindThemePlayground: themeplayground.ThemePlayground(themeplayground.Config{})},
		compositionRenderables(),
		displayRenderables(),
		inputRenderables(),
		feedbackRenderables(),
		navigationRenderables(),
	}
}

func allowedRenderableMethods(t *testing.T) map[string]struct{} {
	t.Helper()

	const componentPackagePrefix = "github.com/araihu/goshtoso/components/"

	methods := make(map[string]struct{}, 170)
	for _, inventory := range publicRenderableInventories() {
		for _, value := range inventory {
			valueType := reflect.TypeOf(value)
			for valueType.Kind() == reflect.Pointer {
				valueType = valueType.Elem()
			}
			require.NotEmpty(t, valueType.Name(), "renderable must use a named concrete type")
			require.True(t, strings.HasPrefix(valueType.PkgPath(), componentPackagePrefix),
				"renderable %s must live under the components module", valueType)

			receiver := strings.TrimPrefix(valueType.PkgPath(), componentPackagePrefix) +
				"." + valueType.Name()
			methods[receiver+".Kind"] = struct{}{}
			methods[receiver+".Render"] = struct{}{}
		}
	}
	require.Len(t, methods, 188)
	return methods
}

func exportedGoFunctions(t *testing.T) (map[string]string, map[string]string) {
	t.Helper()

	functions, methods, err := exportedGoFunctionsFromDir(".")
	require.NoError(t, err)
	return functions, methods
}

func exportedGoFunctionsFromDir(root string) (map[string]string, map[string]string, error) {
	functions := make(map[string]string)
	methods := make(map[string]string)
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") ||
			strings.HasSuffix(path, "_test.go") {
			return nil
		}

		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		packageDir, relativeErr := filepath.Rel(root, filepath.Dir(path))
		if relativeErr != nil {
			return relativeErr
		}
		packagePath := filepath.ToSlash(packageDir)
		if packagePath == "." {
			packagePath = "components"
		}

		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || !function.Name.IsExported() {
				continue
			}
			if function.Recv == nil {
				functions[packagePath+"."+function.Name.Name] = path
				continue
			}
			receiver, receiverErr := receiverName(function.Recv.List[0].Type)
			if receiverErr != nil {
				return fmt.Errorf("%s: exported method %s: %w", path, function.Name.Name, receiverErr)
			}
			methods[packagePath+"."+receiver+"."+function.Name.Name] = path
		}
		return nil
	})

	return functions, methods, err
}

func receiverName(expression ast.Expr) (string, error) {
	switch expression := expression.(type) {
	case *ast.Ident:
		return expression.Name, nil
	case *ast.StarExpr:
		return receiverName(expression.X)
	case *ast.IndexExpr:
		return receiverName(expression.X)
	case *ast.IndexListExpr:
		return receiverName(expression.X)
	case *ast.ParenExpr:
		return receiverName(expression.X)
	default:
		return "", fmt.Errorf("unsupported receiver syntax %T", expression)
	}
}

func writeGoFixture(t *testing.T, root, name, contents string) {
	t.Helper()

	path := filepath.Join(root, filepath.FromSlash(name))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(contents), 0o600))
}
