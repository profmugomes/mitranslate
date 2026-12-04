// Copyright (C) 2024-2026 Murilo Gomes <profmugomes.com.br
// SPDX-License-Identifier: GPL-2.0-only

// Site: https://www.profmugomes.com.br

package controls

import "github.com/profmugomes/mglang/v3"

func LoadTranslations() {
	lang := mglang.GetLang()
	switch lang {
	case "pt":
		mglang.Set("About", "Sobre")
		mglang.Set("Check Update", "Verificar Atualização")
		mglang.Set("Support MiTranslate", "Apoie MiTranslate")
		mglang.Set("About MiTranslate", "Sobre MiTranslate")
		mglang.Set("Language", "Idioma")
		mglang.Set("Translate to", "Traduzir para")
		mglang.Set("Translate", "Traduzir")
		mglang.Set("Switch", "Alternar")
		mglang.Set("Continue", "Continuar")
		mglang.Set("Unable to save the language setting.", "Não foi possível salvar a configuração do idioma.")
	}
}

func T(key string, args ...any) string {
	return mglang.T(key, args...)
}
