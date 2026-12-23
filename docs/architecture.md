# Architecture Draft — selfhosted-vpn

## Overview
A self-hosted VPN project structured around a clean separation between the **control plane** (identity, peer/node config, routing policy) and the **data plane** (encrypted packet forwarding using proven protocols).

## Candidate Architectures
Before implementing the data plane, choose the primary target model:

### Option A: VPS Exit-Node VPN / Proxy
- Client routes selected or all internet traffic through your own VPS.
- Data plane: WireGuard or standard encrypted proxy transport.
- Best for: replacing a commercial VPN subscription.

### Option B: Private Mesh Overlay Network
- Devices connect peer-to-peer with WireGuard tunnels.
- Control plane coordinates public keys, endpoints, and NAT traversal (STUN + relay fallback).
- Best for: securely accessing home/office devices and LAN services remotely.

## Core Modules
1. **Control Plane (`control`)**
   - Node/client registration, key rotation, and peer config distribution.
2. **Data Plane Adapter (`tunnel`)**
   - Manages OS tunnel interfaces and delegates encryption to battle-tested libraries/tools (e.g., WireGuard).
3. **Routing & DNS (`routing`)**
   - Split-tunnel rules, allowed IPs, and DNS leak prevention.
4. **Deployment (`deploy`)**
   - Docker Compose / systemd templates for reproducible self-hosting.
5. **CLI / Admin UI (`cmd`)**
   - Provisioning, status inspection, peer revocation, and diagnostics.

## Security Principles
- Never roll custom cryptography.
- Store private keys locally only; transmit public keys to the control plane.
- Principle of least privilege for OS network capabilities (`CAP_NET_ADMIN`).
