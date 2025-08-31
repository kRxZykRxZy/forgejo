import $ from 'jquery';
import {getCurrentLocale} from '../utils.js';

const {pageData} = window.config;

async function initInputCitationValue(inputContent) {
  // todo: link to citation file
  // todo: add copy button on citation file
}

export async function initCitationFileCopyContent() {
  if (!pageData.citationFileContent) return;

  const inputContent = document.getElementById('citation-copy-content');

  if (!inputContent) return;

  document.getElementById('cite-repo-button')?.addEventListener('click', async (e) => {
    const dropdownBtn = e.target.closest('.ui.dropdown.button');
    dropdownBtn.classList.add('is-loading');

    try {
      try {
        await initInputCitationValue(inputContent);
      } catch (e) {
        console.error(`initCitationFileCopyContent error: ${e}`, e);
        return;
      }

      inputContent.addEventListener('click', () => {
        inputContent.select();
      });
    } finally {
      dropdownBtn.classList.remove('is-loading');
    }

    $('#cite-repo-modal').modal('show');
  });
}
