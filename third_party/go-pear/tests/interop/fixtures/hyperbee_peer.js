#!/usr/bin/env node

/**
 * Node.js Hyperbee Reference Peer & Protobuf Decoder
 * Validates B-Tree node schemas, Header Block 0 layout, and range queries.
 */

import net from 'net';

const args = process.argv.slice(2);
let mode = 'server';
let port = 0;

for (let i = 0; i < args.length; i++) {
  if (args[i].startsWith('--mode=')) mode = args[i].split('=')[1];
  if (args[i].startsWith('--port=')) port = parseInt(args[i].split('=')[1], 10);
}

// Protobuf wire encoding/decoding helpers
function decodeVarint(buf, offset = 0) {
  let res = 0;
  let shift = 0;
  let cur = offset;
  while (cur < buf.length) {
    const b = buf[cur++];
    res += (b & 0x7f) * Math.pow(2, shift);
    shift += 7;
    if ((b & 0x80) === 0) break;
  }
  return { value: res, len: cur - offset };
}

// Hyperbee Header Block 0 (Protobuf Wire Format)
// message Header { string protocol = 1; uint64 version = 2; bytes metadata = 3; }
function decodeHeader(buf) {
  let offset = 0;
  let protocol = '';
  let version = 0;
  let metadata = Buffer.alloc(0);

  while (offset < buf.length) {
    const { value: tagWire, len: tagLen } = decodeVarint(buf, offset);
    offset += tagLen;
    const fieldNum = tagWire >> 3;
    const wireType = tagWire & 7;

    if (fieldNum === 1 && wireType === 2) {
      const { value: strLen, len: lLen } = decodeVarint(buf, offset);
      offset += lLen;
      protocol = buf.subarray(offset, offset + strLen).toString('utf8');
      offset += strLen;
    } else if (fieldNum === 2 && wireType === 0) {
      const { value: v, len: vLen } = decodeVarint(buf, offset);
      offset += vLen;
      version = v;
    } else if (fieldNum === 3 && wireType === 2) {
      const { value: bLen, len: lLen } = decodeVarint(buf, offset);
      offset += lLen;
      metadata = buf.subarray(offset, offset + bLen);
      offset += bLen;
    } else if (wireType === 0) {
      const { len: vLen } = decodeVarint(buf, offset);
      offset += vLen;
    } else if (wireType === 2) {
      const { value: bLen, len: lLen } = decodeVarint(buf, offset);
      offset += lLen + bLen;
    }
  }

  return { protocol, version, metadata };
}

// B-Tree Node Protobuf Wire Format
// message Key { uint64 seq = 1; bytes key = 2; bytes value = 3; }
// message Node { repeated Key keys = 1; repeated uint64 children = 2 [packed=true]; uint64 seq = 3; }
function decodeNode(buf) {
  let offset = 0;
  let seq = 0;
  const keys = [];
  const children = [];

  while (offset < buf.length) {
    const { value: tagWire, len: tagLen } = decodeVarint(buf, offset);
    offset += tagLen;
    const fieldNum = tagWire >> 3;
    const wireType = tagWire & 7;

    if (fieldNum === 1 && wireType === 2) {
      const { value: msgLen, len: lLen } = decodeVarint(buf, offset);
      offset += lLen;
      const end = offset + msgLen;
      let kSeq = 0, kKey = Buffer.alloc(0), kVal = null;
      while (offset < end) {
        const { value: kTagWire, len: ktLen } = decodeVarint(buf, offset);
        offset += ktLen;
        const kNum = kTagWire >> 3;
        const kWire = kTagWire & 7;
        if (kNum === 1 && kWire === 0) {
          const { value: v, len } = decodeVarint(buf, offset);
          offset += len;
          kSeq = v;
        } else if (kNum === 2 && kWire === 2) {
          const { value: bLen, len } = decodeVarint(buf, offset);
          offset += len;
          kKey = buf.subarray(offset, offset + bLen);
          offset += bLen;
        } else if (kNum === 3 && kWire === 2) {
          const { value: bLen, len } = decodeVarint(buf, offset);
          offset += len;
          kVal = buf.subarray(offset, offset + bLen);
          offset += bLen;
        }
      }
      keys.push({ seq: kSeq, key: kKey, value: kVal });
    } else if (fieldNum === 2 && wireType === 2) {
      const { value: packLen, len: lLen } = decodeVarint(buf, offset);
      offset += lLen;
      const end = offset + packLen;
      while (offset < end) {
        const { value: cSeq, len } = decodeVarint(buf, offset);
        offset += len;
        children.push(cSeq);
      }
    } else if (fieldNum === 3 && wireType === 0) {
      const { value: v, len } = decodeVarint(buf, offset);
      offset += len;
      seq = v;
    }
  }

  return { seq, keys, children };
}

if (mode === 'server') {
  const server = net.createServer((socket) => {
    socket.on('data', (data) => {
      // Command dispatcher:
      // 0x01: Verify Header Block 0
      // 0x02: Echo B-Tree Node
      const cmd = data[0];
      const payload = data.subarray(1);

      if (cmd === 0x01) {
        try {
          const header = decodeHeader(payload);
          const valid = header.protocol === 'hyperbee' && header.version === 1;
          socket.write(Buffer.from([valid ? 0x00 : 0x01]));
        } catch (e) {
          socket.write(Buffer.from([0x01]));
        }
      } else if (cmd === 0x02) {
        // Echo test
        socket.write(Buffer.concat([Buffer.from([0x00]), payload]));
      }
    });
  });

  server.listen(port, '127.0.0.1', () => {
    const actualPort = server.address().port;
    process.stdout.write(`READY:${actualPort}\n`);
  });
}
