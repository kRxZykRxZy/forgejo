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
      let rawOnLoad = true;// window.location.hash?.startsWith("#L");

      const raw = this.children[0];
      raw.dataset.tab = "raw"
      raw.classList.add("tab")

      // like in copy-content
      const lineEls = raw.querySelectorAll('.lines-code');
      const code = Array.from(lineEls, (el) => el.textContent).join('');

      const inputType = plugins.input.type(code);
      const parsed = new Cite(code, { forceType: inputType }); // todo: catch errors

      const toggleBar = document.createElement("div")
      toggleBar.classList.add("switch")
      const newButton = (txt, id, active) => {
        const el = document.createElement("button")
        el.innerText = txt
        el.dataset.tab = id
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
        if (!rawOnLoad) {
          bibtex.classList.add("active")
        }
        this.appendChild(bibtex)
        toggleBar.appendChild(newButton("BibTeX", "bibtex", !rawOnLoad))
      } else {
        originalText = "BibTeX"
        rawOnLoad = true
      }

      if (inputType == "@else/yaml") {
        originalText = "CFF"
      }

      const apa = document.createElement("p")
      apa.innerText = parsed.format('bibliography', { lang, template: "apa" });
      apa.dataset.tab = "apa"
      apa.classList.add("tab")
      if (!rawOnLoad) {
        apa.classList.add("active")
      }
      this.appendChild(apa)
      toggleBar.appendChild(newButton("APA", "apa", false))


      toggleBar.prepend(newButton(originalText, "raw", rawOnLoad))
      if (rawOnLoad) {
        raw.classList.add("active")
      }
      toggleBar.style.marginRight = "1rem"
      const toggleBarParent = document.querySelector(".file-header-left")
      toggleBarParent.prepend(toggleBar)
      initTab(toggleBarParent)
    }
  },
);
