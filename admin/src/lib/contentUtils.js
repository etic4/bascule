/**
 * Recherche un nœud dans l'arbre de contenu à partir d'une valeur content_source.
 * @param {Array} tree - arbre de contenu (sections + pages)
 * @param {string} source - valeur content_source (ex: "a-propos", "blog/article", "_index")
 * @returns {object|null} le nœud trouvé ou null
 */
export function findSourceNode(tree, source) {
  for (const node of tree) {
    if (source === "_index" && node.path === "_index.md") return node;
    if (node.is_section && node.path === source + "/") return node;
    if (!node.is_section && node.path === source + ".md") return node;
    if (node.children) {
      const found = findSourceNode(node.children, source);
      if (found) return found;
    }
  }
  return null;
}

/**
 * Résout une valeur content_source en chemin de fichier.
 * @param {string} source - valeur content_source
 * @param {Array} tree - arbre de contenu
 * @returns {string|null} chemin relatif du fichier source ou null
 */
export function sourceToFilePath(source, tree) {
  const node = findSourceNode(tree, source);
  if (!node) return null;
  return node.is_section ? source + "/_index.md" : source + ".md";
}
