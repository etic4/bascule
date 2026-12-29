// prosemirror.js — Ce que l'éditeur utilise de ProseMirror et de markdown-it.
// Un nom ajouté ici demande de relancer « npm run build ».
export { default as markdownit } from 'markdown-it';
export { baseKeymap, lift, setBlockType, toggleMark, wrapIn } from 'prosemirror-commands';
export { history, redo, undo } from 'prosemirror-history';
export {
  ellipsis, emDash, inputRules, smartQuotes, textblockTypeInputRule, wrappingInputRule,
} from 'prosemirror-inputrules';
export { keymap } from 'prosemirror-keymap';
export {
  defaultMarkdownParser, defaultMarkdownSerializer, MarkdownParser, MarkdownSerializer,
  schema as markdownSchema,
} from 'prosemirror-markdown';
export { Schema } from 'prosemirror-model';
export { EditorState, Plugin, Selection, TextSelection } from 'prosemirror-state';
export { Mapping } from 'prosemirror-transform';
export { EditorView } from 'prosemirror-view';
