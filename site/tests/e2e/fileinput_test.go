//go:build e2e && (full || fileinput)

package e2e

import (
	"testing"

	"github.com/mxschmitt/playwright-go"
	"github.com/stretchr/testify/require"
)

func TestFileInputVariants(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping E2E test in short mode")
	}

	_, browser, cleanupPW := setupPlaywright(t)
	defer cleanupPW()

	page := newPage(t, browser)

	_, err := page.Goto(baseURL+"/components/fileinput", playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
	})
	require.NoError(t, err)

	t.Run("DropZoneDefaultStillRenders", func(t *testing.T) {
		dropZone := page.Locator("#fileinput-default [data-fileinput-variant='dropzone']")
		count, err := dropZone.Count()
		require.NoError(t, err)
		require.Equal(t, 1, count)

		classAttr, err := dropZone.GetAttribute("class")
		require.NoError(t, err)
		require.Contains(t, classAttr, "border-dashed")
		require.Contains(t, classAttr, "p-8")

		input := page.Locator("#demoCoverPicture")
		accept, err := input.GetAttribute("accept")
		require.NoError(t, err)
		require.Equal(t, "image/*", accept)

		describedBy, err := input.GetAttribute("aria-describedby")
		require.NoError(t, err)
		require.Equal(t, "demoCoverPicture-helper", describedBy)

		helperText, err := page.Locator("#demoCoverPicture-helper").TextContent()
		require.NoError(t, err)
		require.Equal(t, "PNG, JPG, WebP - Max 5MB", helperText)
	})

	t.Run("UploadVariantUsesTextInputStyle", func(t *testing.T) {
		upload := page.Locator("#fileinput-upload [data-fileinput-variant='upload']")
		count, err := upload.Count()
		require.NoError(t, err)
		require.Equal(t, 1, count)

		classAttr, err := upload.GetAttribute("class")
		require.NoError(t, err)
		require.Contains(t, classAttr, "rounded-radius")
		require.Contains(t, classAttr, "border-outline")
		require.Contains(t, classAttr, "bg-surface-alt")
		require.NotContains(t, classAttr, "border-dashed")
		require.NotContains(t, classAttr, "p-8")

		input := page.Locator("#demoUpload")
		inputClass, err := input.GetAttribute("class")
		require.NoError(t, err)
		require.Contains(t, inputClass, "sr-only")

		inputType, err := input.GetAttribute("type")
		require.NoError(t, err)
		require.Equal(t, "file", inputType)

		name, err := input.GetAttribute("name")
		require.NoError(t, err)
		require.Equal(t, "resume", name)

		accept, err := input.GetAttribute("accept")
		require.NoError(t, err)
		require.Equal(t, ".pdf,.docx", accept)

		labelFor, err := page.Locator("#fileinput-upload [data-fileinput-variant='upload']").GetAttribute("for")
		require.NoError(t, err)
		require.Equal(t, "demoUpload", labelFor)

		helper := page.Locator("#demoUpload-helper")
		helperText, err := helper.TextContent()
		require.NoError(t, err)
		require.Equal(t, "PDF or DOCX - Max 10MB", helperText)

		describedBy, err := input.GetAttribute("aria-describedby")
		require.NoError(t, err)
		require.Equal(t, "demoUpload-helper", describedBy)
	})

	t.Run("UploadVariantShowsSelectedFileName", func(t *testing.T) {
		_, err := page.WaitForFunction("() => typeof Alpine !== 'undefined'", nil)
		require.NoError(t, err)

		input := page.Locator("#demoUpload")
		require.NoError(t, input.SetInputFiles(playwright.InputFile{
			Name:     "portfolio.pdf",
			MimeType: "application/pdf",
			Buffer:   []byte("%PDF-1.4\n"),
		}))

		_, err = page.WaitForFunction(
			"() => document.querySelector('#fileinput-upload [x-text]')?.textContent === 'portfolio.pdf'",
			nil,
			playwright.PageWaitForFunctionOptions{Timeout: playwright.Float(3000)},
		)
		require.NoError(t, err)
	})

	t.Run("LongFileNameStaysInsideGrid", func(t *testing.T) {
		require.NoError(t, page.SetViewportSize(390, 844))
		defer func() { require.NoError(t, page.SetViewportSize(1280, 720)); setThemeMode(t, page, "default", false) }()
		require.NoError(t, page.Locator("#demoUpload").SetInputFiles(playwright.InputFile{Name: "Imagem do Codex 3 de set. de 2026, 17_42_56.pdf", MimeType: "application/pdf", Buffer: []byte("%PDF-1.4\n")}))
		_, err := page.WaitForFunction(`() => document.querySelector('#fileinput-upload [x-text]').textContent.startsWith('Imagem do Codex')`, nil)
		require.NoError(t, err)
		for _, mode := range []struct {
			theme string
			dark  bool
		}{{"default", false}, {"default", true}, {"minimal", false}} {
			setThemeMode(t, page, mode.theme, mode.dark)
			fits, err := page.Locator("#fileinput-upload").Evaluate(`el => {
			const box=el.getBoundingClientRect(), control=el.querySelector('[data-fileinput-variant]').getBoundingClientRect();
			return control.right <= box.right + 1 && control.width <= box.width + 1;
		}`, nil)
			require.NoError(t, err)
			require.Equal(t, true, fits)
		}
	})

	t.Run("DropZoneStatesKeepNativeAttributes", func(t *testing.T) {
		required := page.Locator("#demoDocument")
		requiredAttr, err := required.GetAttribute("required")
		require.NoError(t, err)
		require.Equal(t, "", requiredAttr)

		requiredDropZoneClass, err := page.Locator("#fileinput-required [data-fileinput-variant='dropzone']").GetAttribute("class")
		require.NoError(t, err)
		require.Contains(t, requiredDropZoneClass, "border-dashed")

		disabled := page.Locator("#demoDisabled")
		disabledAttr, err := disabled.GetAttribute("disabled")
		require.NoError(t, err)
		require.Equal(t, "", disabledAttr)

		disabledDropZoneClass, err := page.Locator("#fileinput-disabled [data-fileinput-variant='dropzone']").GetAttribute("class")
		require.NoError(t, err)
		require.Contains(t, disabledDropZoneClass, "opacity-50")
		require.Contains(t, disabledDropZoneClass, "cursor-not-allowed")
	})

	t.Run("NoLabelVariantOmitsVisibleLabel", func(t *testing.T) {
		labels := page.Locator("#fileinput-nolabel span.w-fit")
		count, err := labels.Count()
		require.NoError(t, err)
		require.Equal(t, 0, count)

		input := page.Locator("#demoNoLabel")
		accept, err := input.GetAttribute("accept")
		require.NoError(t, err)
		require.Equal(t, "image/*,.pdf", accept)
	})

}

func TestFileInputFragmentNavNoErrors(t *testing.T) {
	page := newIsolatedPage(t)

	var jsErrors []string
	page.On("pageerror", func(err error) { jsErrors = append(jsErrors, err.Error()) })
	page.On("console", func(m playwright.ConsoleMessage) {
		if m.Type() == "error" {
			jsErrors = append(jsErrors, m.Text())
		}
	})

	_, err := page.Goto(baseURL + "/getting-started")
	require.NoError(t, err)
	_, err = page.WaitForFunction("() => typeof Alpine !== 'undefined'", nil)
	require.NoError(t, err)

	require.NoError(t, page.Locator("a[href='/components/fileinput']").Click())
	_, err = page.WaitForFunction(
		"() => document.querySelectorAll('[data-fileinput-variant=\"dropzone\"]').length >= 1 && document.querySelectorAll('[data-fileinput-variant=\"upload\"]').length === 2",
		nil,
		playwright.PageWaitForFunctionOptions{Timeout: playwright.Float(3000)},
	)
	require.NoError(t, err)

	require.NoError(t, page.Locator("#demoUpload").SetInputFiles(playwright.InputFile{
		Name:     "fragment-resume.pdf",
		MimeType: "application/pdf",
		Buffer:   []byte("%PDF-1.4\n"),
	}))
	_, err = page.WaitForFunction(
		"() => document.querySelector('#fileinput-upload [x-text]')?.textContent === 'fragment-resume.pdf'",
		nil,
		playwright.PageWaitForFunctionOptions{Timeout: playwright.Float(3000)},
	)
	require.NoError(t, err)
	require.Empty(t, jsErrors, "no JS console/page errors on fragment-nav file input page: %v", jsErrors)
}

func TestFileInputValidationState(t *testing.T) {
	page := newIsolatedPage(t)
	_, err := page.Goto(baseURL + "/components/fileinput")
	require.NoError(t, err)
	require.NoError(t, waitForAlpine(page))
	for _, width := range []int{390, 1440} {
		require.NoError(t, page.SetViewportSize(width, 900))
		for _, theme := range []string{"goshtoso", "minimal"} {
			for _, dark := range []bool{false, true} {
				_, err = page.Evaluate(`([theme,dark])=>{document.documentElement.dataset.theme=theme;document.documentElement.classList.toggle('dark',dark)}`, []any{theme, dark})
				require.NoError(t, err)
				for _, id := range []string{"demoUploadError", "demoDropError"} {
					valid, err := page.Evaluate(`id=>{
      const i=document.getElementById(id),r=i.closest('[class~="group/fileinput"]'),c=r.querySelector('[data-fileinput-variant]'),h=r.querySelector('small');
      const label=r.firstElementChild;
      i.focus({preventScroll:true});
      i.setAttribute('aria-invalid','true');
      const danger=document.createElement('span');danger.className='text-danger';r.append(danger);
      const expected=getComputedStyle(danger).color,before=getComputedStyle(c).borderTopColor;
      const upload=c.dataset.fileinputVariant==='upload';
      const invalid=before===expected&&getComputedStyle(h).color===expected&&getComputedStyle(label).color===expected
        &&(!upload||getComputedStyle(c).outlineColor===expected);
      i.removeAttribute('aria-invalid');
      const normal=getComputedStyle(c).borderTopColor!==before&&getComputedStyle(h).color!==expected
        &&getComputedStyle(label).color!==expected&&(!upload||getComputedStyle(c).outlineColor!==expected);
      i.setAttribute('aria-invalid','true');danger.remove();
      const bounds=c.getBoundingClientRect();
      return invalid&&normal&&bounds.left>=0&&bounds.right<=innerWidth+1;
     }`, id)
					require.NoError(t, err)
					require.Equal(t, true, valid, "%d/%s/%t/%s", width, theme, dark, id)
				}
			}
		}
	}
}
