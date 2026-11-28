#!/usr/bin/env node

/**
 * Node.js Hypercore v10 Wire Interop Peer
 * Exposes a reference implementation of the Hypercore v10 wire protocol
 * over TCP for cross-language validation with go-pear.
 */

import net from 'net';
import crypto from 'crypto';

const args = process.argv.slice(2);
let mode = 'server';
let port = 0;
let payloadBlocks = ['block-0: hello from node.js', 'block-1: holepunch wire format'];

for (let i = 0; i < args.length; i++) {
  if (args[i].startsWith('--mode=')) mode = args[i].split('=')[1];
  if (args[i].startsWith('--port=')) port = parseInt(args[i].split('=')[1], 10);
  if (args[i].startsWith('--blocks=')) {
    payloadBlocks = JSON.parse(args[i].split('=')[1]);
  }
}

// Compact-Encoding helper
function encodeUint(val) {
  if (val < 0xfd) {
    return Buffer.from([val]);
  } else if (val <= 0xffff) {
    const buf = Buffer.alloc(3);
    buf[0] = 0xfd;
    buf.writeUInt16LE(val, 1);
    return buf;
  } else if (val <= 0xffffffff) {
    const buf = Buffer.alloc(5);
    buf[0] = 0xfe;
    buf.writeUInt32LE(val, 1);
    return buf;
  } else {
    const buf = Buffer.alloc(9);
    buf[0] = 0xff;
    buf.writeBigUInt64LE(BigInt(val), 1);
    return buf;
  }
}

function decodeUint(buf, offset = 0) {
  const first = buf[offset];
  if (first < 0xfd) return { value: first, len: 1 };
  if (first === 0xfd) return { value: buf.readUInt16LE(offset + 1), len: 3 };
  if (first === 0xfe) return { value: buf.readUInt32LE(offset + 1), len: 5 };
  return { value: Number(buf.readBigUInt64LE(offset + 1)), len: 9 };
}

// Protomux & Hypercore v10 Wire Framing
// Message Types:
// 0: Synchronize (fork, length)
// 1: Request (id, index)
// 2: Cancel
// 3: Data (id, fork, blockIndex, value)

function createSyncMessage(fork, length) {
  const type = Buffer.from([0x00]); // Msg 0: Synchronize
  const payload = Buffer.concat([encodeUint(fork), encodeUint(length)]);
  const msgLen = encodeUint(payload.length + 1);
  return Buffer.concat([msgLen, type, payload]);
}

function createDataMessage(reqId, fork, blockIndex, data) {
  const type = Buffer.from([0x03]); // Msg 3: Data
  const blockBuf = Buffer.from(data);
  const payload = Buffer.concat([
    encodeUint(reqId),
    encodeUint(fork),
    encodeUint(blockIndex),
    encodeUint(blockBuf.length),
    blockBuf,
  ]);
  const msgLen = encodeUint(payload.length + 1);
  return Buffer.concat([msgLen, type, payload]);
}

if (mode === 'server') {
  const server = net.createServer((socket) => {
    // On connection, send Synchronize message declaring length
    socket.write(createSyncMessage(0, payloadBlocks.length));

    let rxBuf = Buffer.alloc(0);

    socket.on('data', (chunk) => {
      rxBuf = Buffer.concat([rxBuf, chunk]);

      while (rxBuf.length > 0) {
        const { value: frameLen, len: lenBytes } = decodeUint(rxBuf, 0);
        if (rxBuf.length < lenBytes + frameLen) break;

        const frame = rxBuf.subarray(lenBytes, lenBytes + frameLen);
        rxBuf = rxBuf.subarray(lenBytes + frameLen);

        const msgType = frame[0];
        const payload = frame.subarray(1);

        if (msgType === 0x00) {
          // Synchronize received from Go peer
          // Reply with sync
          socket.write(createSyncMessage(0, payloadBlocks.length));
        } else if (msgType === 0x01) {
          // Request message: decode reqId and index
          let off = 0;
          const { value: reqId, len: l1 } = decodeUint(payload, off);
          off += l1;
          const { value: blockIdx, len: l2 } = decodeUint(payload, off);
          off += l2;

          if (blockIdx < payloadBlocks.length) {
            const blockContent = payloadBlocks[blockIdx];
            socket.write(createDataMessage(reqId, 0, blockIdx, blockContent));
          }
        } else if (msgType === 0x03) {
          // Data message received from Go peer
          let off = 0;
          const { value: reqId, len: l1 } = decodeUint(payload, off);
          off += l1;
          const { value: fork, len: l2 } = decodeUint(payload, off);
          off += l2;
          const { value: blockIdx, len: l3 } = decodeUint(payload, off);
          off += l3;
          const { value: byteLen, len: l4 } = decodeUint(payload, off);
          off += l4;
          const dataBytes = payload.subarray(off, off + byteLen);

          // Log received data for assertions
          process.stdout.write(`RECEIVED_BLOCK:${blockIdx}:${dataBytes.toString('utf8')}\n`);
        }
      }
    });
  });

  server.listen(port, '127.0.0.1', () => {
    const actualPort = server.address().port;
    process.stdout.write(`READY:${actualPort}\n`);
  });
}
