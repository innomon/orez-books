#!/usr/bin/env node

/**
 * Node.js Hyperdrive Reference Peer
 * Validates Hyperdrive entry encoding, blob partitioning, and virtual file extraction.
 */

import net from 'net';

const args = process.argv.slice(2);
let port = 0;

for (let i = 0; i < args.length; i++) {
  if (args[i].startsWith('--port=')) port = parseInt(args[i].split('=')[1], 10);
}

function decodeUint(buf, offset = 0) {
  const first = buf[offset];
  if (first < 0xfd) return { value: first, len: 1 };
  if (first === 0xfd) return { value: buf.readUInt16LE(offset + 1), len: 3 };
  if (first === 0xfe) return { value: buf.readUInt32LE(offset + 1), len: 5 };
  return { value: Number(buf.readBigUInt64LE(offset + 1)), len: 9 };
}

function decodeString(buf, offset = 0) {
  const { value: len, len: prefixLen } = decodeUint(buf, offset);
  const start = offset + prefixLen;
  const str = buf.subarray(start, start + len).toString('utf8');
  return { value: str, len: prefixLen + len };
}

function decodeEntry(buf) {
  let off = 0;
  const { value: p, len: l1 } = decodeString(buf, off);
  off += l1;
  const { value: flags, len: l2 } = decodeUint(buf, off);
  off += l2;

  const entry = {
    path: p,
    executable: (flags & 0x01) !== 0,
    hasLink: (flags & 0x02) !== 0,
    hasBlob: (flags & 0x04) !== 0,
    hasMeta: (flags & 0x08) !== 0,
  };

  if (entry.hasBlob) {
    const { value: blockOffset, len: b1 } = decodeUint(buf, off); off += b1;
    const { value: blockLength, len: b2 } = decodeUint(buf, off); off += b2;
    const { value: byteOffset, len: b3 } = decodeUint(buf, off); off += b3;
    const { value: byteLength, len: b4 } = decodeUint(buf, off); off += b4;
    entry.blob = { blockOffset, blockLength, byteOffset, byteLength };
  }

  return entry;
}

const server = net.createServer((socket) => {
  socket.on('data', (data) => {
    // 0x01: Decode and Validate Hyperdrive Entry
    const cmd = data[0];
    const payload = data.subarray(1);

    if (cmd === 0x01) {
      try {
        const entry = decodeEntry(payload);
        const resp = JSON.stringify(entry);
        const respBuf = Buffer.from(resp, 'utf8');
        socket.write(Buffer.concat([Buffer.from([0x00]), respBuf]));
      } catch (err) {
        socket.write(Buffer.from([0x01]));
      }
    }
  });
});

server.listen(port, '127.0.0.1', () => {
  const actualPort = server.address().port;
  process.stdout.write(`READY:${actualPort}\n`);
});
