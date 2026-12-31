---
name: ad-attack
description: 'Invoke for authorized Active Directory/Windows internal engagements: enumeration, Kerberos, ADCS, delegation, relay.'
---

# Active Directory

## Fluxo
1. Recon: `nmap -p 53,88,135,139,389,445,464,636,3268,3269,5985,5986,9389`; `enum4linux-ng -A`; `nxc smb CIDR` (null/guest, shares, users, pass-pol).
2. Coleta: SharpHound `-c All` → BloodHound; `ldapdomaindump`.
3. Kerberos: kerbrute userenum; `GetNPUsers.py` (AS-REP), `GetUserSPNs.py` (Kerberoast); hashcat 18200/13100.
4. ADCS: `certipy find` → ESC1–8; delegação/RBCD/shadow credentials; LAPS/GMSA.
5. Relay: responder + `ntlmrelayx.py` (SMB signing off), mitm6/coercer/PetitPotam → SOCKS.
6. Pivô: Kerberos TGT/ST (`getTGT.py`/`getST.py`), proxychains; parar se DC degradar.
## Evidência
Caminho + comando/saída/hash; não persistir nem exfiltrar.
