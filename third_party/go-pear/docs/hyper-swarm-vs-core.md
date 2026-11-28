# Hypercore vs Hyperswarm

Hypercore and Hyperswarm are both open-source, decentralized building blocks developed by Holepunch, but they handle entirely different parts of the peer-to-peer (P2P) stack.
In short: Hypercore is for data storage, while Hyperswarm is for networking and peer discovery
------------------------------

## Core Differences

| Feature | Hypercore | Hyperswarm |
| --- | --- | --- |
| Primary Role | Data Storage & Integrity | Networking & Connectivity |
| What it is | A secure, distributed append-only log. | A decentralized peer-discovery network. |
| Key Function | Organises data into a cryptographically signed feed where data can only be added, never modified or deleted. | Locates other computers (peers) interested in the same data and establishes direct connections between them. |
| Analogy | A digital notebook that anyone can read from, but only the owner can write in. | A phonebook and switchboard that helps you find and call other people holding the same notebook. |

------------------------------

## How They Work Together

When you build a decentralized application using the Holepunch ecosystem:

   1. Hypercore structures your application data (like a database, files, or chat messages) and ensures that peers can verify the data hasn't been tampered with.
   2. Hyperswarm looks up the cryptographic key of that Hypercore on a Distributed Hash Table (DHT), finds other online peers who have it, and punches through home routers (NAT hole punching) to connect your computer directly to them.
   3. Once Hyperswarm connects the peers, Hypercore streams the missing data blocks over that connection.

Would you like to see a basic Node.js code example showing how to connect a Hypercore instance over Hyperswarm, or are you exploring them for a specific project idea?
