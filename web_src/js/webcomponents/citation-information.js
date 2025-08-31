import '@citation-js/plugin-software-formats'
import '@citation-js/plugin-bibtex'
import '@citation-js/plugin-csl'
import { Cite, plugins } from '@citation-js/core'

import { getCurrentLocale } from '../utils.js';
import { showElem, hideElem } from '../utils/dom.js';
import { initTab } from '../modules/tab.ts';

window.customElements.define(
  'citation-information',
  class extends HTMLElement {
    connectedCallback() {
      if (this.children.length != 1) {
        console.warn("expected one child, got", this.children.length)
        return
      }

      const lang = getCurrentLocale() || 'en-US';

      const raw = this.children[0];
      raw.dataset.tab = "raw"
      raw.classList.add("tab", "active")

      // like in copy-content
      const lineEls = raw.querySelectorAll('.lines-code');
      const code = Array.from(lineEls, (el) => el.textContent).join('');

      const inputType = plugins.input.type(code);
      const parsed = new Cite(code, { forceType: inputType }); // todo: catch errors

      const toggleBar = document.createElement("div")
      toggleBar.classList.add("switch")
      const newButton = (txt, id, tooltip, active) => {
        const el = document.createElement("button")
        el.innerText = txt
        el.dataset.tab = id
        if (tooltip) {
          el.dataset.tooltipContent = tooltip
        }
        el.classList.add("item")
        if (active) {
          el.classList.add("active")
        }
        return el
      }
      let originalText = "Original"

      console.log(parsed, inputType)
      if (inputType != "@biblatex/text") {
        const bibtex = document.createElement("pre")
        bibtex.innerText = parsed.format('bibtex', { lang });
        bibtex.dataset.tab = "bibtex"
        bibtex.classList.add("tab")
        bibtex.style.paddingLeft = "1rem"
        this.appendChild(bibtex)
        toggleBar.appendChild(newButton("BibTeX", "bibtex", ""))
      } else {
        originalText = "BibTeX"
      }

      if (inputType != "@else/yaml") {
        const cff = document.createElement("pre")
        cff.innerText = parsed.format('cff', { lang });
        cff.dataset.tab = "cff"
        cff.classList.add("tab")
        cff.style.padding = "1rem"
        cff.style.margin = 0
        this.appendChild(cff)
        toggleBar.appendChild(newButton("CFF", "cff", "Citation File Format"))
      } else {
        originalText = "CFF"
      }

      const apa = document.createElement("p")
      apa.innerText = parsed.format('bibliography', { lang, template: "apa" });
      apa.dataset.tab = "apa"
      apa.classList.add("tab")
      apa.style.padding = "1rem"
      this.appendChild(apa)
      toggleBar.appendChild(newButton("APA", "apa", "American Psychological Association Style"))


      toggleBar.prepend(newButton(originalText, "raw", "", true))
      toggleBar.style.marginRight = "1rem"
      const toggleBarParent = document.querySelector(".file-header-left")
      toggleBarParent.prepend(toggleBar)
      initTab(toggleBarParent)
    }
  },
);
