export const ALLOWED = new Set([
  "MIT",
  "MIT-0",
  "ISC",
  "0BSD",
  "BSD-2-Clause",
  "BSD-3-Clause",
  "Apache-2.0",
  "BlueOak-1.0.0",
  "CC0-1.0",
  "CC-BY-4.0",
  "OFL-1.1",
  "Unicode-3.0",
]);

const tokenize = (expression) => expression.match(/\(|\)|[^\s()]+/gu) ?? [];

const parse = (tokens) => {
  let at = 0;
  const peek = () => tokens[at]?.toUpperCase();
  const or = () => {
    const parts = [and()];
    while (peek() === "OR") {
      at += 1;
      parts.push(and());
    }
    return parts.length === 1 ? parts[0] : { or: parts };
  };
  const and = () => {
    const parts = [term()];
    while (peek() === "AND") {
      at += 1;
      parts.push(term());
    }
    return parts.length === 1 ? parts[0] : { and: parts };
  };
  const term = () => {
    const token = tokens[at++];
    if (token === undefined || token === ")") throw new Error("bad expression");
    if (token === "(") {
      const inner = or();
      if (tokens[at++] !== ")") throw new Error("bad expression");
      return inner;
    }
    if (peek() === "WITH") {
      at += 2;
      return { id: `${token} WITH ${tokens[at - 1]}` };
    }
    return { id: token };
  };
  const tree = or();
  if (at !== tokens.length) throw new Error("bad expression");
  return tree;
};

const choose = (node) => {
  if (node.id !== undefined) return ALLOWED.has(node.id) ? node.id : null;
  if (node.or !== undefined) {
    for (const part of node.or) {
      const chosen = choose(part);
      if (chosen !== null) return chosen;
    }
    return null;
  }
  const chosen = node.and.map(choose);
  return chosen.includes(null) ? null : [...new Set(chosen)].join(" AND ");
};

export function resolveExpression(component, expression) {
  let tree;
  try {
    tree = parse(tokenize(String(expression ?? "")));
  } catch {
    throw new Error(
      `${component}: unreadable licence expression "${expression}"`,
    );
  }
  const chosen = choose(tree);
  if (chosen === null) {
    throw new Error(
      `${component}: licence "${expression}" is not on the allowed list`,
    );
  }
  return chosen;
}
