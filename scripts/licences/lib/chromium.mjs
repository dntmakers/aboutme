import { brotliDecompressSync, gunzipSync } from "node:zlib";

const decompress = (bytes) => {
  if (bytes[0] === 0x1e && bytes[1] === 0x9b)
    return brotliDecompressSync(bytes.subarray(8));
  if (bytes[0] === 0x1f && bytes[1] === 0x8b) return gunzipSync(bytes);
  return bytes;
};

export function creditsFrom(pak) {
  if (pak.readUInt32LE(0) !== 5)
    throw new Error("unsupported Chromium pak version");
  const count = pak.readUInt16LE(8);
  for (let i = 0; i < count; i += 1) {
    const at = 12 + i * 6;
    const bytes = pak.subarray(
      pak.readUInt32LE(at + 2),
      pak.readUInt32LE(at + 8),
    );
    let text;
    try {
      text = decompress(bytes);
    } catch {
      continue;
    }
    if (
      text.includes("<title>Credits</title>") &&
      text.includes('class="product"')
    )
      return text;
  }
  throw new Error("the Chromium resources hold no third-party credits");
}
