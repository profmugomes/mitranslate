// Copyright (C) 2024-2026 Murilo Gomes <profmugomes.com.br
// SPDX-License-Identifier: GPL-2.0-only

// Site: https://www.profmugomes.com.br

package main

import (
	"log"
	"net/url"
	"os/exec"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/profmugomes/mgdialogbox/v3"
	"github.com/profmugomes/mgsettings/v5"
	"github.com/profmugomes/mgsmartflow/v3"

	c "profmugomes/mitranslate/controls"
)

const VERSION_APP string = "5.0.0"

var a fyne.App

func main() {
	c.LoadTranslations()
	
	cfg, err := mgsettings.Load("mitranslate", true)
	if err !=nil {
		log.Fatal(err)
	}

	sIcon := fyne.NewStaticResource("mitranslate.png", resourceAppIconPngData)
	
	a = app.NewWithID("br.com.profmugomes.mitranslate")
	a.SetIcon(sIcon)

	w := a.NewWindow("MiTranslate")
	w.SetFixedSize(true)
	w.CenterOnScreen()
	w.Resize(fyne.NewSize(800, 374))

	mnuAbout := fyne.NewMenu(c.T("About"),
		fyne.NewMenuItem(c.T("Check Update"), func() {
			url, _ := url.Parse("https://github.com/profmugomes/mitranslate/releases")
			a.OpenURL(url)
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(c.T("Support MiTranslate"), func() {
			url, _ := url.Parse("https://github.com/sponsors/profmugomes")
			a.OpenURL(url)
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(c.T("About MiTranslate"), func() {
			showAbout()
		}),
	)

	w.SetMainMenu(fyne.NewMainMenu(mnuAbout))

	flow := mgsmartflow.New()

	lblIdioma := widget.NewLabel(c.T("Language"))
	lblIdioma.TextStyle = fyne.TextStyle{Bold: true}
	cboIdioma := widget.NewSelect(listIdiomas, func(data string) {
		cfg.SetString("idioma", data)
		if err := cfg.Save(); err != nil {
			mgdialogbox.NewAlert(a, "MiTranslate", c.T("Unable to save the language setting."), true, c.T("Continue"), nil)
		}
	})
	cboIdioma.PlaceHolder = " "
	cboIdioma.SetSelected(cfg.GetString("idioma", "en-English"))

	txtIdioma := widget.NewEntry()
	txtIdioma.MultiLine = true
	txtIdioma.Wrapping = fyne.TextWrapBreak

	lblTraduzirPara := widget.NewLabel(c.T("Translate to"))
	lblTraduzirPara.TextStyle = fyne.TextStyle{Bold: true}
	cboTraduzirPara := widget.NewSelect(listIdiomas, func(data string) {
		cfg.SetString("traduzirpara", data)
		if err := cfg.Save(); err != nil {
			mgdialogbox.NewAlert(a, "MiTranslate", c.T("Unable to save the language setting."), true, c.T("Continue"), nil)
		}
	})
	cboTraduzirPara.PlaceHolder = " "
	cboTraduzirPara.SetSelected(cfg.GetString("traduzirpara", "pt-BR-Portuguese (Brazilian)"))

	txtTraduzirPara := widget.NewEntry()
	txtTraduzirPara.MultiLine = true
	txtTraduzirPara.Wrapping = fyne.TextWrapBreak
	
	flow.AddColumn(
		container.NewVBox(lblIdioma, cboIdioma),
		container.NewVBox(lblTraduzirPara, cboTraduzirPara),
	)
	
	flow.AddColumn(txtIdioma, txtTraduzirPara)

	flow.Resize(txtIdioma, 392, 200)
	flow.Resize(txtTraduzirPara, 400, 200)

	btnTraduzir := widget.NewButton(c.T("Translate"), func() {
		sIdioma := strings.Split(cboIdioma.Selected, "-")
		sTraduzirPara := strings.Split(cboTraduzirPara.Selected, "-")

		go func() {
			var out strings.Builder
			cmd := exec.Command("/usr/bin/trans", "-b", strings.Join([]string{sIdioma[0], sTraduzirPara[0]}, ":"), txtIdioma.Text)
			cmd.Stdout = &out

			err := cmd.Run()

			if err != nil {
				log.Fatal(err)
			}

			fyne.Do(func() {
				txtTraduzirPara.Text = out.String()
				txtTraduzirPara.Refresh()
			})
		}()
	})

	btnAlternar := widget.NewButton(c.T("Switch"), func() {
		sIdioma := cboIdioma.Selected
		sTextIdioma := txtIdioma.Text

		cboIdioma.SetSelected(cboTraduzirPara.Selected)
		cboTraduzirPara.SetSelected(sIdioma)

		txtIdioma.Text = txtTraduzirPara.Text
		txtTraduzirPara.Text = sTextIdioma
		txtIdioma.Refresh()
		txtTraduzirPara.Refresh()
	})

	flow.AddColumn(btnTraduzir, btnAlternar)

	w.SetContent(flow.Container)
	w.ShowAndRun()
}
