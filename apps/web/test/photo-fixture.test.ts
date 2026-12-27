import { createHash } from 'node:crypto';
import { crc32, inflateSync } from 'node:zlib';
import { describe, expect, it } from 'vitest';

import {
  FIXED_PHOTO_DATA_URL,
  FIXED_PHOTO_SHA256,
} from '../app/pages/_harness/photo-fixture';

const SIZE = 192;
const FRAME = 8;

const prefix = 'data:image/png;base64,';
const bytes = Buffer.from(FIXED_PHOTO_DATA_URL.slice(prefix.length), 'base64');

function expectedPixel(x: number, y: number): number[] {
  if (y < FRAME) return [220, 38, 38, 255];
  if (y >= SIZE - FRAME) return [37, 99, 235, 255];
  if (x < FRAME) return [234, 138, 0, 255];
  if (x >= SIZE - FRAME) return [22, 163, 74, 255];
  if (Math.abs(x - y) < 4) return [17, 24, 39, 255];
  const right = x >= SIZE / 2;
  if (y < SIZE / 2) {
    return right ? [125, 211, 252, 255] : [253, 224, 71, 255];
  }
  return right ? [196, 181, 253, 255] : [134, 239, 172, 255];
}

function chunks(): { type: string; data: Buffer }[] {
  expect(bytes.subarray(0, 8).toString('hex')).toBe('89504e470d0a1a0a');
  const found = [];
  let offset = 8;
  while (offset < bytes.length) {
    const end = offset + 8 + bytes.readUInt32BE(offset);
    expect(end + 4).toBeLessThanOrEqual(bytes.length);
    expect(bytes.readUInt32BE(end))
      .toBe(crc32(bytes.subarray(offset + 4, end)));
    found.push({
      type: bytes.toString('latin1', offset + 4, offset + 8),
      data: bytes.subarray(offset + 8, end),
    });
    offset = end + 4;
  }
  return found;
}

describe('harness photo fixture', () => {
  it('matches its recorded digest', () => {
    expect(FIXED_PHOTO_DATA_URL.startsWith(prefix)).toBe(true);
    expect(createHash('sha256').update(bytes).digest('hex'))
      .toBe(FIXED_PHOTO_SHA256);
  });

  it('decodes every row of the framed synthetic pattern', () => {
    const [header, data, end, ...rest] = chunks();
    expect([header?.type, data?.type, end?.type]).toEqual(
      ['IHDR', 'IDAT', 'IEND']);
    expect(rest).toEqual([]);
    expect(header?.data.toString('hex'))
      .toBe('000000c0000000c00806000000');
    const raw = inflateSync(data!.data);
    const stride = 1 + SIZE * 4;
    expect(raw.length).toBe(stride * SIZE);
    const expected = Buffer.alloc(stride * SIZE);
    for (let y = 0; y < SIZE; y += 1) {
      for (let x = 0; x < SIZE; x += 1) {
        expected.set(expectedPixel(x, y), y * stride + 1 + x * 4);
      }
    }
    expect(raw.equals(expected)).toBe(true);
  });
});
