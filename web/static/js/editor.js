/**
 * Adytum - Éditeur WYSIWYG Universel (TipTap 2 + Markdown + Highlight.js + Tables + Images)
 * Initialisation automatique compatible avec le cycle de vie HTMX.
 */

import { Editor } from 'https://esm.sh/@tiptap/core@2.2.4';
import StarterKit from 'https://esm.sh/@tiptap/starter-kit@2.2.4';
import { Markdown } from 'https://esm.sh/tiptap-markdown@0.8.10';
import TextStyle from 'https://esm.sh/@tiptap/extension-text-style@2.2.4';
import Color from 'https://esm.sh/@tiptap/extension-color@2.2.4';
import CodeBlockLowlight from 'https://esm.sh/@tiptap/extension-code-block-lowlight@2.2.4';
import { common, createLowlight } from 'https://esm.sh/lowlight@3.1.0';
import Table from 'https://esm.sh/@tiptap/extension-table@2.2.4';
import TableRow from 'https://esm.sh/@tiptap/extension-table-row@2.2.4';
import TableHeader from 'https://esm.sh/@tiptap/extension-table-header@2.2.4';
import TableCell from 'https://esm.sh/@tiptap/extension-table-cell@2.2.4';
import Image from 'https://esm.sh/@tiptap/extension-image@2.2.4';

const lowlight = createLowlight(common);

// Extension de TableCell pour supporter la couleur de fond
const CustomTableCell = TableCell.extend({
    addAttributes() {
        return {
            ...this.parent?.(),
            backgroundColor: {
                default: null,
                parseHTML: element => element.style.backgroundColor || null,
                renderHTML: attributes => {
                    if (!attributes.backgroundColor) return {};
                    return { style: `background-color: ${attributes.backgroundColor}` };
                },
            },
        };
    },
});

// Extension de TableHeader pour supporter la couleur de fond
const CustomTableHeader = TableHeader.extend({
    addAttributes() {
        return {
            ...this.parent?.(),
            backgroundColor: {
                default: null,
                parseHTML: element => element.style.backgroundColor || null,
                renderHTML: attributes => {
                    if (!attributes.backgroundColor) return {};
                    return { style: `background-color: ${attributes.backgroundColor}` };
                },
            },
        };
    },
});

window.TipTap = {
    Editor,
    StarterKit,
    Markdown,
    TextStyle,
    Color,
    CodeBlockLowlight,
    lowlight,
    Table,
    TableRow,
    TableHeader: CustomTableHeader,
    TableCell: CustomTableCell,
    Image,
};
window.dispatchEvent(new CustomEvent('tiptap:ready'));

// Formule de calcul automatique sur colonne de tableau (Somme Σ, Moyenne x̄)
window.computeTableFormula = function(editor, type) {
    const selection = window.getSelection();
    if (!selection || !selection.anchorNode) return;
    const node = selection.anchorNode.nodeType === 1 ? selection.anchorNode : selection.anchorNode.parentElement;
    const cellEl = node ? node.closest('td, th') : null;
    if (!cellEl) {
        alert("Veuillez positionner votre curseur dans une cellule de tableau.");
        return;
    }
    const rowEl = cellEl.closest('tr');
    const tableEl = cellEl.closest('table');
    if (!rowEl || !tableEl) return;

    const colIndex = Array.from(rowEl.children).indexOf(cellEl);
    if (colIndex === -1) return;

    const numbers = [];
    const allRows = Array.from(tableEl.querySelectorAll('tr'));
    const currentRowIndex = allRows.indexOf(rowEl);

    for (let r = 0; r < currentRowIndex; r++) {
        const cell = allRows[r].children[colIndex];
        if (cell) {
            const rawText = cell.innerText.trim().replace(/\s/g, '').replace(',', '.');
            const match = rawText.match(/-?\d+(\.\d+)?/);
            if (match) {
                const num = parseFloat(match[0]);
                if (!isNaN(num)) numbers.push(num);
            }
        }
    }

    if (numbers.length === 0) {
        alert("Aucun nombre détecté dans les cellules au-dessus de cette colonne.");
        return;
    }

    let result = 0;
    if (type === 'sum') {
        result = numbers.reduce((acc, v) => acc + v, 0);
    } else if (type === 'avg') {
        result = numbers.reduce((acc, v) => acc + v, 0) / numbers.length;
    }

    const formatted = Number.isInteger(result) ? result.toString() : result.toFixed(2);
    editor.chain().focus().insertContent(formatted).run();
};

/**
 * Insertion programmatique d'image dans l'éditeur TipTap actif
 */
window.insertImageIntoActiveEditor = function(url, title) {
    if (window._activeTipTapEditor) {
        window._activeTipTapEditor.chain().focus().setImage({
            src: url,
            alt: title || '',
            title: title || '',
        }).run();
        return true;
    }
    return false;
};

/**
 * Ouvre la modale réutilisable de médiathèque d'images (/documents/picker)
 */
window.openImagePickerModal = async function() {
    let container = document.getElementById('image-picker-container');
    if (!container) {
        container = document.createElement('div');
        container.id = 'image-picker-container';
        document.body.appendChild(container);
    }
    try {
        const res = await fetch('/documents/picker');
        if (!res.ok) throw new Error('Impossible de charger la médiathèque (statut ' + res.status + ')');
        const html = await res.text();
        container.innerHTML = html;
        container.querySelectorAll('script').forEach(oldScript => {
            const newScript = document.createElement('script');
            Array.from(oldScript.attributes).forEach(attr => newScript.setAttribute(attr.name, attr.value));
            newScript.appendChild(document.createTextNode(oldScript.innerHTML));
            oldScript.parentNode.replaceChild(newScript, oldScript);
        });
    } catch (err) {
        console.error("Erreur ouverture médiathèque:", err);
        alert("Erreur lors de l'ouverture de la médiathèque : " + err.message);
    }
};

/**
 * Visionneuse plein écran / Lightbox interactive
 */
window.openImageLightbox = function(src, alt) {
    const existing = document.getElementById('adytum-lightbox');
    if (existing) existing.remove();

    let fullSrc = src;
    if (src.includes('/documents/') && src.includes('/raw?size=')) {
        fullSrc = src.replace(/size=(thumb|medium)/, 'size=original');
    }

    const lightbox = document.createElement('div');
    lightbox.id = 'adytum-lightbox';
    lightbox.className = 'adytum-image-lightbox';
    lightbox.innerHTML = `
        <button type="button" class="adytum-lightbox-close" aria-label="Fermer" title="Fermer (Échap)">&times;</button>
        <img src="${fullSrc}" alt="${alt || ''}" class="adytum-lightbox-img" />
        ${alt ? `<div class="adytum-lightbox-caption">${alt}</div>` : ''}
    `;

    function closeLightbox() {
        lightbox.remove();
        document.removeEventListener('keydown', handleKey);
    }

    function handleKey(e) {
        if (e.key === 'Escape') closeLightbox();
    }

    lightbox.querySelector('.adytum-lightbox-close').addEventListener('click', closeLightbox);
    lightbox.addEventListener('click', (e) => {
        if (e.target === lightbox) closeLightbox();
    });
    document.addEventListener('keydown', handleKey);

    document.body.appendChild(lightbox);
};

// Écouteur global pour ouvrir la Lightbox au clic sur toute image de contenu
document.addEventListener('click', (e) => {
    const img = e.target.closest('.knowledge-content img, .prose img, .editor-image');
    if (!img) return;
    if (img.closest('.picker-image-card') || img.closest('.tiptap-toolbar')) return;
    e.preventDefault();
    window.openImageLightbox(img.src, img.alt || img.title || '');
});

/**
 * Génère le balisage HTML de la barre d'outils TipTap
 */
function getToolbarHTML() {
    return `
    <div class="tiptap-toolbar flex flex-col bg-slate-50 border-b border-slate-200 text-slate-700">
        <!-- Ligne 1 : Outils généraux -->
        <div class="flex flex-wrap items-center gap-1.5 p-2">
            <!-- Formatage de base -->
            <button type="button" data-action="bold" class="rounded p-1.5 text-xs font-bold hover:bg-slate-200 transition cursor-pointer" title="Gras (Ctrl+B)">B</button>
            <button type="button" data-action="italic" class="rounded p-1.5 text-xs italic hover:bg-slate-200 transition cursor-pointer" title="Italique (Ctrl+I)">I</button>
            <button type="button" data-action="strike" class="rounded p-1.5 text-xs line-through hover:bg-slate-200 transition cursor-pointer" title="Barré">S</button>
            
            <span class="h-4 w-[1px] bg-slate-300 mx-0.5"></span>

            <!-- Niveaux de titres -->
            <button type="button" data-action="h1" class="rounded px-2 py-1 text-xs font-bold hover:bg-slate-200 transition cursor-pointer" title="Titre 1">H1</button>
            <button type="button" data-action="h2" class="rounded px-2 py-1 text-xs font-bold hover:bg-slate-200 transition cursor-pointer" title="Titre 2">H2</button>
            <button type="button" data-action="h3" class="rounded px-2 py-1 text-xs font-bold hover:bg-slate-200 transition cursor-pointer" title="Titre 3">H3</button>

            <span class="h-4 w-[1px] bg-slate-300 mx-0.5"></span>

            <!-- Palette de couleurs de texte -->
            <div class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-1.5 py-0.5 shadow-2xs">
                <span class="tiptap-color-indicator h-3 w-3 rounded-full border border-slate-300 bg-slate-900 shrink-0" title="Couleur actuelle"></span>
                <div class="flex items-center gap-0.5">
                    <button type="button" data-color="#0f172a" class="h-4 w-4 rounded-full bg-slate-900 hover:scale-110 transition cursor-pointer" title="Noir"></button>
                    <button type="button" data-color="#2563eb" class="h-4 w-4 rounded-full bg-blue-600 hover:scale-110 transition cursor-pointer" title="Bleu"></button>
                    <button type="button" data-color="#4f46e5" class="h-4 w-4 rounded-full bg-indigo-600 hover:scale-110 transition cursor-pointer" title="Indigo"></button>
                    <button type="button" data-color="#059669" class="h-4 w-4 rounded-full bg-emerald-600 hover:scale-110 transition cursor-pointer" title="Émeraude"></button>
                    <button type="button" data-color="#d97706" class="h-4 w-4 rounded-full bg-amber-600 hover:scale-110 transition cursor-pointer" title="Ambre"></button>
                    <button type="button" data-color="#dc2626" class="h-4 w-4 rounded-full bg-rose-600 hover:scale-110 transition cursor-pointer" title="Rouge"></button>
                    <button type="button" data-color="#7c3aed" class="h-4 w-4 rounded-full bg-purple-600 hover:scale-110 transition cursor-pointer" title="Violet"></button>
                </div>
                <input type="color" class="tiptap-color-picker h-4 w-4 cursor-pointer rounded border-0 bg-transparent p-0" title="Couleur personnalisée" />
                <button type="button" data-color="reset" class="rounded px-1 text-[10px] text-slate-400 hover:text-slate-700 transition" title="Effacer la couleur">✕</button>
            </div>

            <span class="h-4 w-[1px] bg-slate-300 mx-0.5"></span>

            <!-- Listes et citations -->
            <button type="button" data-action="bulletList" class="rounded p-1.5 text-xs hover:bg-slate-200 transition cursor-pointer" title="Liste à puces">• Liste</button>
            <button type="button" data-action="orderedList" class="rounded p-1.5 text-xs hover:bg-slate-200 transition cursor-pointer" title="Liste numérotée">1. Liste</button>
            <button type="button" data-action="blockquote" class="rounded p-1.5 text-xs hover:bg-slate-200 transition cursor-pointer" title="Citation">” Citation</button>

            <span class="h-4 w-[1px] bg-slate-300 mx-0.5"></span>

            <!-- Bloc de code avec langage -->
            <div class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white p-0.5 shadow-2xs">
                <button type="button" data-action="codeBlock" class="rounded p-1 text-xs font-mono font-semibold hover:bg-slate-100 transition cursor-pointer" title="Insérer bloc de code">&lt;/&gt;</button>
                <select class="tiptap-code-lang rounded border-0 bg-transparent px-1.5 py-0.5 text-[11px] font-medium text-slate-700 outline-none cursor-pointer">
                    <option value="plaintext">Texte brut</option>
                    <option value="go">Go</option>
                    <option value="python">Python</option>
                    <option value="javascript">JavaScript</option>
                    <option value="typescript">TypeScript</option>
                    <option value="sql">SQL</option>
                    <option value="html">HTML / XML</option>
                    <option value="css">CSS</option>
                    <option value="bash">Bash</option>
                    <option value="json">JSON</option>
                    <option value="yaml">YAML</option>
                    <option value="rust">Rust</option>
                </select>
            </div>

            <span class="h-4 w-[1px] bg-slate-300 mx-0.5"></span>

            <!-- Insertion Tableau -->
            <button type="button" data-table-action="insertTable" class="inline-flex items-center gap-1 rounded-lg border border-slate-300 bg-white px-2 py-1 text-xs font-semibold text-slate-700 hover:bg-indigo-50 hover:text-indigo-600 hover:border-indigo-300 transition shadow-2xs cursor-pointer" title="Insérer un tableau (3x3)">
                <svg class="w-3.5 h-3.5 text-indigo-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 10h18M3 14h18M10 3v18M14 3v18M5 3h14a2 2 0 012 2v14a2 2 0 01-2 2H5a2 2 0 01-2-2V5a2 2 0 012-2z"/>
                </svg>
                <span>+ Tableau</span>
            </button>

            <span class="h-4 w-[1px] bg-slate-300 mx-0.5"></span>

            <!-- Actions d'Insertion d'Image (Upload direct & Médiathèque) -->
            <div class="inline-flex items-center gap-1 rounded-lg border border-slate-300 bg-white p-0.5 shadow-2xs">
                <label data-image-action="upload" class="tiptap-upload-label inline-flex items-center gap-1 rounded px-2 py-1 text-xs font-semibold text-slate-700 hover:bg-sky-50 hover:text-sky-600 transition cursor-pointer select-none" title="Importer une image depuis votre appareil">
                    <svg class="w-3.5 h-3.5 text-sky-600 pointer-events-none" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z"/>
                    </svg>
                    <span class="tiptap-upload-text pointer-events-none">+ Image</span>
                    <input type="file" accept="image/*" class="tiptap-image-file-input sr-only" style="position:absolute;width:1px;height:1px;padding:0;margin:-1px;overflow:hidden;clip:rect(0,0,0,0);white-space:nowrap;border:0;" />
                </label>
                <button type="button" data-image-action="picker" class="rounded px-2 py-1 text-xs font-semibold text-slate-700 hover:bg-slate-100 hover:text-slate-900 transition cursor-pointer" title="Choisir dans la médiathèque existante">
                    📚 Médiathèque
                </button>
            </div>

            <span class="h-4 w-[1px] bg-slate-300 mx-0.5"></span>

            <!-- Historique -->
            <button type="button" data-action="undo" class="rounded p-1.5 text-xs hover:bg-slate-200 transition cursor-pointer" title="Annuler">↩</button>
            <button type="button" data-action="redo" class="rounded p-1.5 text-xs hover:bg-slate-200 transition cursor-pointer" title="Rétablir">↪</button>

            <!-- Bascule source Markdown -->
            <button type="button" class="btn-toggle-raw ml-auto rounded px-2 py-1 text-[11px] font-medium text-slate-500 hover:text-slate-800 hover:bg-slate-200 transition cursor-pointer" title="Basculer entre visuel et texte brut">Source</button>
        </div>

        <!-- Ligne 2 : Outils contextuels de gestion des tableaux -->
        <div class="tiptap-table-tools opacity-40 pointer-events-none flex flex-wrap items-center gap-1.5 border-t border-slate-200/80 bg-slate-100/70 px-2 py-1.5 text-xs transition-opacity">
            <span class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider mr-1">Tableau :</span>

            <div class="inline-flex items-center rounded border border-slate-200 bg-white p-0.5 shadow-2xs">
                <button type="button" data-table-action="addRowBefore" class="rounded px-1.5 py-0.5 text-[11px] hover:bg-slate-100 text-slate-700 transition cursor-pointer" title="Ajouter une ligne au-dessus">+Ligne ↑</button>
                <button type="button" data-table-action="addRowAfter" class="rounded px-1.5 py-0.5 text-[11px] hover:bg-slate-100 text-slate-700 transition cursor-pointer" title="Ajouter une ligne en-dessous">+Ligne ↓</button>
                <button type="button" data-table-action="deleteRow" class="rounded px-1.5 py-0.5 text-[11px] hover:bg-rose-50 text-rose-600 transition cursor-pointer" title="Supprimer la ligne">-Ligne</button>
            </div>

            <div class="inline-flex items-center rounded border border-slate-200 bg-white p-0.5 shadow-2xs">
                <button type="button" data-table-action="addColumnBefore" class="rounded px-1.5 py-0.5 text-[11px] hover:bg-slate-100 text-slate-700 transition cursor-pointer" title="Ajouter une colonne à gauche">+Col ←</button>
                <button type="button" data-table-action="addColumnAfter" class="rounded px-1.5 py-0.5 text-[11px] hover:bg-slate-100 text-slate-700 transition cursor-pointer" title="Ajouter une colonne à droite">+Col →</button>
                <button type="button" data-table-action="deleteColumn" class="rounded px-1.5 py-0.5 text-[11px] hover:bg-rose-50 text-rose-600 transition cursor-pointer" title="Supprimer la colonne">-Col</button>
            </div>

            <div class="inline-flex items-center rounded border border-slate-200 bg-white p-0.5 shadow-2xs">
                <button type="button" data-table-action="mergeCells" class="rounded px-1.5 py-0.5 text-[11px] hover:bg-slate-100 text-slate-700 transition cursor-pointer" title="Fusionner les cellules">Fusionner</button>
                <button type="button" data-table-action="splitCell" class="rounded px-1.5 py-0.5 text-[11px] hover:bg-slate-100 text-slate-700 transition cursor-pointer" title="Scinder la cellule">Scinder</button>
                <button type="button" data-table-action="toggleHeaderCell" class="rounded px-1.5 py-0.5 text-[11px] hover:bg-slate-100 text-slate-700 transition cursor-pointer" title="Basculer en-tête">En-tête</button>
            </div>

            <div class="inline-flex items-center gap-1 rounded border border-slate-200 bg-white px-1.5 py-0.5 shadow-2xs">
                <span class="text-[10px] text-slate-500 font-medium">Fond :</span>
                <div class="flex items-center gap-0.5">
                    <button type="button" data-cell-bg="#f8fafc" class="h-3.5 w-3.5 rounded border border-slate-300 bg-slate-50 hover:scale-110 transition cursor-pointer" title="Gris clair"></button>
                    <button type="button" data-cell-bg="#dbeafe" class="h-3.5 w-3.5 rounded border border-blue-200 bg-blue-100 hover:scale-110 transition cursor-pointer" title="Bleu clair"></button>
                    <button type="button" data-cell-bg="#d1fae5" class="h-3.5 w-3.5 rounded border border-emerald-200 bg-emerald-100 hover:scale-110 transition cursor-pointer" title="Émeraude clair"></button>
                    <button type="button" data-cell-bg="#fef3c7" class="h-3.5 w-3.5 rounded border border-amber-200 bg-amber-100 hover:scale-110 transition cursor-pointer" title="Ambre clair"></button>
                    <button type="button" data-cell-bg="#ffe4e6" class="h-3.5 w-3.5 rounded border border-rose-200 bg-rose-100 hover:scale-110 transition cursor-pointer" title="Rose clair"></button>
                    <button type="button" data-cell-bg="#ede9fe" class="h-3.5 w-3.5 rounded border border-purple-200 bg-purple-100 hover:scale-110 transition cursor-pointer" title="Violet clair"></button>
                    <button type="button" data-cell-bg="#0f172a" class="h-3.5 w-3.5 rounded border border-slate-900 bg-slate-900 hover:scale-110 transition cursor-pointer" title="En-tête foncé"></button>
                </div>
                <input type="color" class="tiptap-cell-color-picker h-3.5 w-3.5 cursor-pointer rounded border-0 bg-transparent p-0" title="Couleur libre" />
                <button type="button" data-cell-bg="reset" class="rounded px-1 text-[10px] text-slate-400 hover:text-slate-700 transition cursor-pointer" title="Réinitialiser">✕</button>
            </div>

            <div class="inline-flex items-center rounded border border-slate-200 bg-white p-0.5 shadow-2xs">
                <button type="button" data-table-calc="sum" class="rounded px-1.5 py-0.5 text-[11px] font-mono hover:bg-indigo-50 text-indigo-700 transition cursor-pointer" title="Somme colonne au-dessus">Σ Somme</button>
                <button type="button" data-table-calc="avg" class="rounded px-1.5 py-0.5 text-[11px] font-mono hover:bg-indigo-50 text-indigo-700 transition cursor-pointer" title="Moyenne colonne au-dessus">x̄ Moyenne</button>
            </div>

            <button type="button" data-table-action="deleteTable" class="ml-auto rounded px-2 py-0.5 text-[11px] font-semibold text-rose-600 hover:bg-rose-50 border border-rose-200 transition cursor-pointer" title="Supprimer le tableau entier">Suppr. Tableau</button>
        </div>
    </div>`;
}

/**
 * Enveloppe automatiquement un <textarea> existant pour lui adjoindre la barre d'outils et la surface TipTap
 */
function wrapTextareaInWysiwyg(textarea) {
    if (textarea.closest('[data-wysiwyg-editor]')) {
        return textarea.closest('[data-wysiwyg-editor]');
    }

    const minHeight = textarea.dataset.minHeight || (textarea.rows ? `${Math.max(textarea.rows * 28, 140)}px` : '180px');
    const placeholder = textarea.placeholder || '';

    const isSplitForm = textarea.classList.contains('split-form-textarea') || textarea.closest('.split-form-main-body');

    const container = document.createElement('div');
    container.setAttribute('data-wysiwyg-editor', 'true');
    if (isSplitForm) {
        container.className = 'wysiwyg-container flex-1 h-full min-h-0 flex flex-col rounded-xl border border-slate-200 bg-white shadow-2xs overflow-hidden';
    } else {
        container.className = 'wysiwyg-container rounded-xl border border-slate-300 bg-white shadow-2xs focus-within:border-indigo-500 transition overflow-hidden';
    }

    container.innerHTML = getToolbarHTML();

    const surface = document.createElement('div');
    if (isSplitForm) {
        surface.className = 'tiptap-editor-surface knowledge-content prose max-w-none p-6 flex-1 min-h-0 overflow-y-auto outline-none text-slate-800 text-sm';
    } else {
        surface.className = 'tiptap-editor-surface knowledge-content prose max-w-none p-4 outline-none text-slate-800 text-sm';
        surface.style.minHeight = minHeight;
    }
    if (placeholder) {
        surface.setAttribute('data-placeholder', placeholder);
    }
    container.appendChild(surface);

    textarea.parentNode.insertBefore(container, textarea);
    textarea.classList.add('hidden');
    container.appendChild(textarea);

    return container;
}

/**
 * Initialise une instance TipTap sur un conteneur donné ou un <textarea>
 */
export async function initWysiwygEditor(target) {
    if (!target) return;

    let container = target;
    if (target.tagName === 'TEXTAREA') {
        container = wrapTextareaInWysiwyg(target);
    }

    if (!container || container.dataset.initialized === 'true') return;

    const textarea = container.querySelector('textarea');
    const editorEl = container.querySelector('.tiptap-editor-surface');
    const toolbar = container.querySelector('.tiptap-toolbar');
    const form = container.closest('form');
    const toggleBtn = form?.querySelector('.btn-toggle-raw') || container.querySelector('.btn-toggle-raw');

    if (!textarea || !editorEl) return;

    container.dataset.initialized = 'true';

    if (container._tiptapInstance) {
        try { container._tiptapInstance.destroy(); } catch (e) {}
    }

    const editor = new window.TipTap.Editor({
        element: editorEl,
        extensions: [
            window.TipTap.StarterKit.configure({
                heading: { levels: [1, 2, 3] },
                codeBlock: false,
            }),
            window.TipTap.TextStyle,
            window.TipTap.Color,
            window.TipTap.CodeBlockLowlight.configure({
                lowlight: window.TipTap.lowlight,
                defaultLanguage: 'plaintext',
            }),
            window.TipTap.Table.configure({
                resizable: true,
            }),
            window.TipTap.TableRow,
            window.TipTap.TableHeader,
            window.TipTap.TableCell,
            window.TipTap.Image.configure({
                inline: false,
                allowBase64: true,
                HTMLAttributes: {
                    class: 'editor-image rounded-xl border border-slate-200 shadow-sm my-4 max-w-full cursor-zoom-in transition-transform hover:scale-[1.01]',
                },
            }),
            window.TipTap.Markdown.configure({
                html: true,
                transformPastedText: true,
                transformCopiedText: true,
            }),
        ],
        content: textarea.value || '',
        onFocus() {
            window._activeTipTapEditor = editor;
        },
        onUpdate({ editor }) {
            textarea.value = editor.storage.markdown.getMarkdown();
            textarea.dispatchEvent(new Event('input', { bubbles: true }));
        },
        onSelectionUpdate({ editor }) {
            if (!toolbar) return;
            toolbar.querySelectorAll('button[data-action]').forEach(btn => {
                const action = btn.dataset.action;
                let isActive = false;
                if (action === 'bold') isActive = editor.isActive('bold');
                else if (action === 'italic') isActive = editor.isActive('italic');
                else if (action === 'strike') isActive = editor.isActive('strike');
                else if (action === 'h1') isActive = editor.isActive('heading', { level: 1 });
                else if (action === 'h2') isActive = editor.isActive('heading', { level: 2 });
                else if (action === 'h3') isActive = editor.isActive('heading', { level: 3 });
                else if (action === 'bulletList') isActive = editor.isActive('bulletList');
                else if (action === 'orderedList') isActive = editor.isActive('orderedList');
                else if (action === 'blockquote') isActive = editor.isActive('blockquote');
                else if (action === 'codeBlock') isActive = editor.isActive('codeBlock');

                btn.classList.toggle('bg-indigo-100', isActive);
                btn.classList.toggle('text-indigo-700', isActive);
                btn.classList.toggle('font-bold', isActive);
            });

            // Couleur active
            const currentColor = editor.getAttributes('textStyle').color;
            const colorIndicator = toolbar.querySelector('.tiptap-color-indicator');
            if (colorIndicator) {
                colorIndicator.style.backgroundColor = currentColor || '#0f172a';
            }

            // Langage code actif
            const langSelect = toolbar.querySelector('.tiptap-code-lang');
            if (langSelect) {
                if (editor.isActive('codeBlock')) {
                    const currentLang = editor.getAttributes('codeBlock').language || 'plaintext';
                    langSelect.value = currentLang;
                    langSelect.classList.add('border-indigo-500', 'bg-indigo-50', 'text-indigo-700', 'font-semibold');
                } else {
                    langSelect.classList.remove('border-indigo-500', 'bg-indigo-50', 'text-indigo-700', 'font-semibold');
                }
            }

            // Tableau actif
            const isTableActive = editor.isActive('table');
            toolbar.querySelectorAll('[data-table-action]').forEach(btn => {
                if (btn.dataset.tableAction === 'insertTable') {
                    btn.classList.toggle('bg-indigo-100', isTableActive);
                    btn.classList.toggle('text-indigo-700', isTableActive);
                } else {
                    btn.disabled = !isTableActive;
                    btn.classList.toggle('opacity-30', !isTableActive);
                    btn.classList.toggle('cursor-not-allowed', !isTableActive);
                }
            });

            const tableToolsPanel = toolbar.querySelector('.tiptap-table-tools');
            if (tableToolsPanel) {
                tableToolsPanel.classList.toggle('opacity-40', !isTableActive);
                tableToolsPanel.classList.toggle('pointer-events-none', !isTableActive);
            }
        }
    });

    container._tiptapInstance = editor;
    window._activeTipTapEditor = editor;

    if (toolbar) {
        // Sélecteur de fichier d'image upload
        const fileInput = toolbar.querySelector('.tiptap-image-file-input');
        if (fileInput) {
            fileInput.addEventListener('change', async (e) => {
                const file = e.target.files?.[0];
                if (!file) return;

                const uploadLabel = toolbar.querySelector('[data-image-action="upload"]');
                const textSpan = uploadLabel ? uploadLabel.querySelector('.tiptap-upload-text') : null;
                const origText = textSpan ? textSpan.textContent : '+ Image';
                if (textSpan) {
                    textSpan.textContent = 'Envoi...';
                }

                try {
                    const formData = new FormData();
                    formData.append('file', file);
                    formData.append('title', file.name.replace(/\.[^/.]+$/, ''));

                    const res = await fetch('/documents/upload', {
                        method: 'POST',
                        headers: {
                            'Accept': 'application/json',
                        },
                        body: formData,
                    });

                    if (!res.ok) {
                        const errText = await res.text();
                        throw new Error(errText || 'Statut HTTP ' + res.status);
                    }

                    const data = await res.json();
                    const imgUrl = data.url || `/documents/${data.id}/raw?size=medium`;
                    const imgTitle = data.title || file.name;

                    editor.chain().focus().setImage({
                        src: imgUrl,
                        alt: imgTitle,
                        title: imgTitle,
                    }).run();
                } catch (err) {
                    console.error("Erreur upload image:", err);
                    alert("Erreur lors de l'import de l'image : " + err.message);
                } finally {
                    fileInput.value = '';
                    if (textSpan) {
                        textSpan.textContent = origText;
                    }
                }
            });
        }

        toolbar.addEventListener('click', (e) => {
            // Actions d'Image
            const imgBtn = e.target.closest('[data-image-action]');
            if (imgBtn) {
                window._activeTipTapEditor = editor;
                const act = imgBtn.dataset.imageAction;
                if (act === 'upload') {
                    // Si c'est un <label>, on laisse l'action native du navigateur ouvrir le dialogue !
                    if (imgBtn.tagName !== 'LABEL') {
                        e.preventDefault();
                        if (fileInput) fileInput.click();
                    }
                } else if (act === 'picker') {
                    e.preventDefault();
                    window.openImagePickerModal();
                }
                return;
            }

            // Couleurs de texte
            const colorBtn = e.target.closest('[data-color]');
            if (colorBtn) {
                e.preventDefault();
                const color = colorBtn.dataset.color;
                if (color === 'reset') editor.chain().focus().unsetColor().run();
                else editor.chain().focus().setColor(color).run();
                return;
            }

            // Couleurs de fond de cellule
            const cellBgBtn = e.target.closest('[data-cell-bg]');
            if (cellBgBtn) {
                e.preventDefault();
                const bg = cellBgBtn.dataset.cellBg;
                if (bg === 'reset') editor.chain().focus().setCellAttribute('backgroundColor', null).run();
                else editor.chain().focus().setCellAttribute('backgroundColor', bg).run();
                return;
            }

            // Actions de tableau
            const tableActionBtn = e.target.closest('[data-table-action]');
            if (tableActionBtn) {
                e.preventDefault();
                const act = tableActionBtn.dataset.tableAction;
                switch (act) {
                    case 'insertTable': editor.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run(); break;
                    case 'addColumnBefore': editor.chain().focus().addColumnBefore().run(); break;
                    case 'addColumnAfter': editor.chain().focus().addColumnAfter().run(); break;
                    case 'deleteColumn': editor.chain().focus().deleteColumn().run(); break;
                    case 'addRowBefore': editor.chain().focus().addRowBefore().run(); break;
                    case 'addRowAfter': editor.chain().focus().addRowAfter().run(); break;
                    case 'deleteRow': editor.chain().focus().deleteRow().run(); break;
                    case 'mergeCells': editor.chain().focus().mergeCells().run(); break;
                    case 'splitCell': editor.chain().focus().splitCell().run(); break;
                    case 'toggleHeaderCell': editor.chain().focus().toggleHeaderCell().run(); break;
                    case 'deleteTable': editor.chain().focus().deleteTable().run(); break;
                }
                return;
            }

            // Calculs de formules
            const calcBtn = e.target.closest('[data-table-calc]');
            if (calcBtn) {
                e.preventDefault();
                window.computeTableFormula(editor, calcBtn.dataset.tableCalc);
                return;
            }

            // Actions standards
            const btn = e.target.closest('button[data-action]');
            if (!btn) return;
            e.preventDefault();
            const action = btn.dataset.action;
            const langSelect = toolbar.querySelector('.tiptap-code-lang');
            const selectedLang = langSelect ? langSelect.value : 'plaintext';

            switch (action) {
                case 'bold': editor.chain().focus().toggleBold().run(); break;
                case 'italic': editor.chain().focus().toggleItalic().run(); break;
                case 'strike': editor.chain().focus().toggleStrike().run(); break;
                case 'h1': editor.chain().focus().toggleHeading({ level: 1 }).run(); break;
                case 'h2': editor.chain().focus().toggleHeading({ level: 2 }).run(); break;
                case 'h3': editor.chain().focus().toggleHeading({ level: 3 }).run(); break;
                case 'bulletList': editor.chain().focus().toggleBulletList().run(); break;
                case 'orderedList': editor.chain().focus().toggleOrderedList().run(); break;
                case 'blockquote': editor.chain().focus().toggleBlockquote().run(); break;
                case 'codeBlock': editor.chain().focus().toggleCodeBlock({ language: selectedLang }).run(); break;
                case 'undo': editor.chain().focus().undo().run(); break;
                case 'redo': editor.chain().focus().redo().run(); break;
            }
        });

        // Sélecteur de couleur personnalisée
        const customColorPicker = toolbar.querySelector('.tiptap-color-picker');
        if (customColorPicker) {
            customColorPicker.addEventListener('input', (e) => {
                editor.chain().focus().setColor(e.target.value).run();
            });
        }

        // Sélecteur de couleur de cellule personnalisée
        const cellColorPicker = toolbar.querySelector('.tiptap-cell-color-picker');
        if (cellColorPicker) {
            cellColorPicker.addEventListener('input', (e) => {
                editor.chain().focus().setCellAttribute('backgroundColor', e.target.value).run();
            });
        }

        // Sélecteur de langage de code
        const langSelect = toolbar.querySelector('.tiptap-code-lang');
        if (langSelect) {
            langSelect.addEventListener('change', (e) => {
                const lang = e.target.value;
                if (editor.isActive('codeBlock')) {
                    editor.chain().focus().updateAttributes('codeBlock', { language: lang }).run();
                } else {
                    editor.chain().focus().toggleCodeBlock({ language: lang }).run();
                }
            });
        }
    }

    if (toggleBtn) {
        toggleBtn.addEventListener('click', (e) => {
            e.preventDefault();
            const isRawHidden = textarea.classList.contains('hidden');
            if (isRawHidden) {
                textarea.value = editor.storage.markdown.getMarkdown();
                textarea.classList.remove('hidden');
                editorEl.classList.add('hidden');
                if (toolbar) toolbar.classList.add('opacity-40', 'pointer-events-none');
                toggleBtn.textContent = 'Visuel';
            } else {
                editor.commands.setContent(textarea.value);
                textarea.classList.add('hidden');
                editorEl.classList.remove('hidden');
                if (toolbar) toolbar.classList.remove('opacity-40', 'pointer-events-none');
                toggleBtn.textContent = 'Source';
            }
        });
    }

    if (form) {
        form.addEventListener('htmx:configRequest', () => {
            if (textarea.classList.contains('hidden')) {
                textarea.value = editor.storage.markdown.getMarkdown();
            }
        });
        form.addEventListener('submit', () => {
            if (textarea.classList.contains('hidden')) {
                textarea.value = editor.storage.markdown.getMarkdown();
            }
        });
    }
}

/**
 * Recherche et initialise automatiquement tous les éditeurs dans un conteneur DOM
 */
export function autoInitWysiwygEditors(root) {
    const scope = root || document;
    const selectors = [
        '[data-wysiwyg-editor]',
        '[data-editor]',
        'textarea.wysiwyg-editor',
        '.wysiwyg-editor',
    ];

    scope.querySelectorAll(selectors.join(', ')).forEach(el => {
        if (el.tagName === 'TEXTAREA' || el.querySelector('textarea')) {
            initWysiwygEditor(el);
        }
    });
}

// Exposer globalement sur window pour appel direct
window.initWysiwygEditor = initWysiwygEditor;
window.autoInitWysiwygEditors = autoInitWysiwygEditors;

// Écouteurs de cycle de vie DOM & HTMX
if (typeof htmx !== 'undefined') {
    htmx.onLoad(function(content) {
        autoInitWysiwygEditors(content);
    });
}

if (document.readyState === 'complete' || document.readyState === 'interactive') {
    autoInitWysiwygEditors(document);
} else {
    document.addEventListener('DOMContentLoaded', () => {
        autoInitWysiwygEditors(document);
    });
}

document.addEventListener('htmx:afterSwap', (evt) => {
    if (evt.detail && evt.detail.target) {
        autoInitWysiwygEditors(evt.detail.target);
    }
});

document.body?.addEventListener('htmx:beforeCleanupElement', (evt) => {
    if (evt.detail && evt.detail.elt) {
        const containers = evt.detail.elt.querySelectorAll ? evt.detail.elt.querySelectorAll('[data-wysiwyg-editor], .wysiwyg-container') : [];
        containers.forEach(container => {
            if (container._tiptapInstance) {
                try { container._tiptapInstance.destroy(); } catch (e) {}
                container._tiptapInstance = null;
            }
        });
        if (evt.detail.elt._tiptapInstance) {
            try { evt.detail.elt._tiptapInstance.destroy(); } catch (e) {}
            evt.detail.elt._tiptapInstance = null;
        }
    }
});
