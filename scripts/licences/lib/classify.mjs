const normalize = (text) =>
  text
    .toLowerCase()
    .replace(/^[\s>#*/]+/gmu, "")
    .replace(/["'`\u2018\u2019\u201c\u201d]/gu, "")
    .replace(/\s+/gu, " ");

const grant =
  "permission is hereby granted, free of charge, to any person obtaining a copy";
const iscGrant =
  "permission to use, copy, modify, and/or distribute this software for any purpose";
const bsdGrant = "redistribution and use in source and binary forms";

export function classify(text) {
  const t = normalize(text);
  const found = [];
  if (
    /apache license,? version 2\.0|apache license version 2\.0, january 2004/u.test(
      t,
    )
  ) {
    found.push("Apache-2.0");
  }
  if (t.includes(grant)) {
    found.push(t.includes("the above copyright notice") ? "MIT" : "MIT-0");
  }
  if (
    t.includes(iscGrant) ||
    t.includes(
      "permission to use, copy, modify, and distribute this software for any purpose with or without fee",
    )
  ) {
    found.push(
      t.includes("provided that the above copyright notice") ? "ISC" : "0BSD",
    );
  }
  if (t.includes(bsdGrant)) {
    found.push(
      /neither the name|names? of (its|the) contributors|may be used to endorse or promote/u.test(
        t,
      )
        ? "BSD-3-Clause"
        : "BSD-2-Clause",
    );
  }
  if (/mozilla public license,? (version )?2\.0/u.test(t))
    found.push("MPL-2.0");
  else if (/gnu affero general public license,? version 3/u.test(t))
    found.push("AGPL-3.0-only");
  else if (/gnu lesser general public license,? version/u.test(t))
    found.push("LGPL-3.0-only");
  else if (/gnu general public license,? version/u.test(t))
    found.push("GPL-3.0-only");
  if (/blue oak model license/u.test(t)) found.push("BlueOak-1.0.0");
  if (/cc0 1\.0 universal/u.test(t)) found.push("CC0-1.0");
  if (/attribution 4\.0 international/u.test(t)) found.push("CC-BY-4.0");
  if (/sil open font license,? version 1\.1/u.test(t)) found.push("OFL-1.1");
  if (/unicode license v3/u.test(t)) found.push("Unicode-3.0");
  return [...new Set(found)];
}
