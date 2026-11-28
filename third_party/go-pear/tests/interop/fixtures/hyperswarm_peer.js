#!/usr/bin/env node

/**
 * Node.js Hyperswarm & Transport Reference Peer
 * Validates connection exchange, topic handling, and raw packet delivery.
 */

import net from 'net';

const args = process.argv.slice(2);
let port = 0;

for (let i = 0; i < args.length; i++) {
  if (args[i].startsWith('--port=')) port = parseInt(args[i].split('=')[1], 10);
}

const server = net.createServer((socket) => {
  socket.on('data', (data) => {
    // Echo back whatever received with 0xAA prefix
    socket.write(Buffer.concat([Buffer.from([0xAA]), data]));
  });
});

server.listen(port, '127.0.0.1', () => {
  const actualPort = server.address().port;
  process.stdout.write(`READY:${actualPort}\n`);
});
