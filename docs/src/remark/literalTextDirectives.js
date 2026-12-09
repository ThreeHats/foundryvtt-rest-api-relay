/**
 * Restores `:param` route segments that MDX would otherwise eat.
 *
 * Docusaurus enables remark-directive for admonitions, and its text-directive
 * syntax claims a colon followed by a name — so a heading like
 * `## GET /journals/:uuid/pages` parses `:uuid` as a directive and renders as
 * `GET /journals//pages`, in the heading, its anchor id, and the table of
 * contents. This site uses no text directives (admonitions are container
 * directives, `:::note`), so every textDirective node is turned back into the
 * literal source text it was written as.
 *
 * Runs via beforeDefaultRemarkPlugins so the headings/TOC plugins see the
 * repaired tree.
 */

function attributesToText(attributes) {
  const entries = Object.entries(attributes || {});
  if (entries.length === 0) return '';
  const parts = entries.map(([key, value]) => {
    if (key === 'id') return `#${value}`;
    if (key === 'class') return `.${String(value).split(/\s+/).join('.')}`;
    return value == null || value === '' ? key : `${key}="${value}"`;
  });
  return `{${parts.join(' ')}}`;
}

function literalize(node) {
  const label = node.children || [];
  const hasLabel = label.length > 0;
  const nodes = [{ type: 'text', value: `:${node.name}${hasLabel ? '[' : ''}` }];
  nodes.push(...label);
  const tail = `${hasLabel ? ']' : ''}${attributesToText(node.attributes)}`;
  if (tail) nodes.push({ type: 'text', value: tail });
  return nodes;
}

function walk(node) {
  if (!node || !Array.isArray(node.children)) return;
  const out = [];
  for (const child of node.children) {
    if (child.type === 'textDirective') {
      walk(child);
      out.push(...literalize(child));
    } else {
      walk(child);
      out.push(child);
    }
  }
  node.children = out;
}

module.exports = function literalTextDirectives() {
  return (tree) => walk(tree);
};
