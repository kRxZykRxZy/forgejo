import '@citation-js/plugin-software-formats';
import '@citation-js/plugin-bibtex';
import {Cite, plugins} from '@citation-js/core';

import {getCurrentLocale} from '../utils.js';
import {initTab} from '../modules/tab.ts';

window.customElements.define(
  'citation-information',
  class extends HTMLElement {
    connectedCallback() {
      const children = this.children; // eslint-disable-line wc/no-child-traversal-in-connectedcallback
      if (children.length !== 1) {
        console.warn('<citation-information> expected one child, got', children.length);
        return;
      }

      const lang = getCurrentLocale() || 'en-US';

      const raw = children[0];
      raw.dataset.tab = 'raw';
      raw.classList.add('tab', 'active');

      // like in copy-content
      const lineEls = raw.querySelectorAll('.lines-code');
      const code = Array.from(lineEls, (el) => el.textContent).join('');

      const inputType = plugins.input.type(code);
      const parsed = new Cite(code, {forceType: inputType}); // TODO: catch parse error and show a friendlier error message

      const toggleBar = document.createElement('div');
      toggleBar.classList.add('switch');
      const newButton = (txt, id, tooltip, active) => {
        const el = document.createElement('button');
        el.textContent = txt;
        el.dataset.tab = id;
        if (tooltip) {
          el.dataset.tooltipContent = tooltip;
        }
        el.classList.add('item');
        if (active) {
          el.classList.add('active');
        }
        return el;
      };
      let originalText = 'Original';
      let originalTooltip = '';

      if (inputType !== '@biblatex/text') {
        const bibtex = document.createElement('pre');
        bibtex.textContent = parsed.format('bibtex', {lang}).trim();
        bibtex.dataset.tab = 'bibtex';
        bibtex.classList.add('tab');
        bibtex.style.paddingLeft = '1rem';
        this.append(bibtex);
        toggleBar.append(newButton('BibTeX', 'bibtex', ''));
      } else {
        originalText = 'BibTeX';
      }

      if (inputType !== '@else/yaml') {
        const cff = document.createElement('pre');
        cff.textContent = parsed.format('cff', {lang});
        cff.dataset.tab = 'cff';
        cff.classList.add('tab');
        cff.style.padding = '1rem';
        cff.style.margin = 0;
        this.append(cff);
        toggleBar.append(newButton('CFF', 'cff', 'Citation File Format'));
      } else {
        originalText = 'CFF';
        originalTooltip = 'Citation File Format';
      }

      toggleBar.prepend(newButton(originalText, 'raw', originalTooltip, true));
      toggleBar.style.marginRight = '1rem';
      const toggleBarParent = document.querySelector('.file-header-left');
      toggleBarParent.prepend(toggleBar);
      initTab(toggleBarParent);
    }
  },
);
