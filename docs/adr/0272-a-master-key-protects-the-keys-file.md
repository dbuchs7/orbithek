# ADR-0272: A master key protects the keys file at rest

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. Request of 2026-11-29, from the review of release v0.21.6, which listed the protection of `keys.wal` among the larger gaps; ADR-0026 names it as a separate decision. Accepted by the maintainer on 2026-11-29.
- **Open question:** whether the master key should come from a key service (a KMS, a hardware module) instead of the environment; whether the other journals — accounts, audit, settings, whose content is not sealed with item keys — should be encrypted at rest too; and whether a backup should be readable with its passphrase alone, without the master key, by storing the keys in the clear inside the already encrypted backup.
- **Question checked:** 2026-11

## Context and problem statement

ADR-0026 encrypts the content of every item with a key of its own and keeps the keys in `keys.wal`, so that destroying a key erases the item's content from the event log. It says plainly what that does not give: "the data is not encrypted at rest against someone who copies the whole directory: the keys are next to it. That is a separate decision (a master key or OS-level encryption)."

Someone who obtains the data directory — a disk taken out of service, a volume's snapshot, a file-level copy made by a backup tool outside the product — reads every item, since `events.wal` and `keys.wal` lie side by side.

The question: how are the keys kept so that the data directory alone reads nothing, without changing how content is sealed or how a key is destroyed?

## Decision drivers

- The data directory alone must not suffice to read content.
- Crypto-shredding (ADR-0026) must work unchanged: a destroyed key is gone from the file.
- An installation that sets nothing behaves as before; turning the protection on must not need a migration by hand.
- A wrong or missing key must be told at once and clearly, never read as "no keys".
- The key must be replaceable.
- No new dependency; the standard library's AES-GCM, as content is sealed already.
- Secrets come from the environment, as the backup's passphrase does (ADR-0073).

## Considered options

1. Leave it to the operating system: an encrypted disk or volume.
2. A master key from the environment that wraps each item's key in `keys.wal`.
3. Derive every item's key from a master key instead of storing keys.
4. Encrypt whole files (`keys.wal`, `events.wal`) under a master key.

## Decision outcome

Chosen option: **2, a master key that wraps each item's key**, because it closes the gap ADR-0026 names with the least change: content is sealed as before, a key is destroyed as before, and only how a key lies on disk differs.

- **The key.** 32 random bytes, given in base64 or as 64 hexadecimal digits in `OT_MASTER_KEY`, or as the first line of the file `OT_MASTER_KEY_FILE` names. `orbithek master-key` prints a new one. It is never written to the data directory. A variable that is set but unusable stops the server: a typing error must not leave the keys unprotected.
- **Wrapping.** A record of `keys.wal` holds keys either as they are (`add`) or wrapped (`wrapped`), each key encrypted with AES-256-GCM under the master key, a random nonce in front, bound to the item's ID as associated data, so a record cannot be given to another item. The record names the master key by the first 8 bytes of a hash of it (`master`), which tells a wrong key apart at once and reveals nothing usable of a random 256-bit key.
- **Turning it on.** The first start with a master key reads the keys as they lie and writes the file anew, every key wrapped — the same rewrite that removes a destroyed key (temporary file, fsync, rename). From then on new keys are appended wrapped.
- **Without it.** A data directory whose keys are wrapped does not open without the master key (`storage.ErrMasterKey`), with a message that names the variables. There is no way around it: without the master key the content is lost.
- **Replacing and taking off.** With the new key as the master key and the old one in `OT_MASTER_KEY_PREVIOUS` (or `…_PREVIOUS_FILE`), a start rewrites every key under the new one. With only the previous key given, a start writes the keys as they are again: the protection is off. Leaving the previous key set afterwards changes nothing.
- **Shredding** is unchanged: the rewrite leaves the destroyed key out, wrapped or not.
- **Other commands.** `check`, `restore` and `import -from backup` open data directories and read the same variables.
- **Backups.** A backup holds `keys.wal` as it lies, so wrapped. Restoring needs the same master key; the backup's passphrase alone no longer suffices. That is intended — a backup's files must not be the way around the master key — and it is the operator's duty to keep the key where the backups are not, and not to lose it.
- **What it does not do.** It protects the keys on disk. A running server holds them in memory; whoever controls the server reads what it reads. Journals that are not sealed with item keys (accounts with password hashes, the audit trail, settings) are as before. Blocks of the old file released by the rewrite may survive on the medium until reused, as ADR-0026 notes for destroyed keys; after turning the protection on, the earlier unwrapped keys may thus linger in free blocks.

### Consequences

- **Positive:** the data directory alone reads nothing; no change to sealing, shredding, the codec or the event log; an installation without a master key is untouched; the key can be replaced.
- **Negative / trade-offs accepted:** one more secret that must not be lost — losing it loses all content, including every backup made while it was set. Restoring a backup needs two secrets. The protection ends where the server runs.
- **Follow-ups / risks to watch:** the documentation of restore must say that the master key is needed; a key service as the source of the master key is an open question.

## Pros and cons of the options

### Option 1: the operating system's encryption

Strongest form: disk encryption is mature, covers every file — also those this decision leaves out — and costs the product nothing; a product should not reinvent it.

- Good: covers everything; no code.
- Bad: it protects a disk that is off. A volume's snapshot taken from the running host, a copy made by a backup tool, or a container volume on a shared host is read in the clear. It is the operator's to set up and cannot be told from inside the product. It complements this decision and is still recommended.

### Option 2: wrap each key

Strongest form: the keys are the one thing that turns the log into content; protecting exactly them is the smallest change with the full effect on content.

- Good: small, backwards compatible, shredding intact.
- Bad: another secret to keep; not everything in the directory is covered.

### Option 3: derive keys from the master key

Strongest form: no keys file at all — nothing to copy, nothing to lose but one key.

- Good: nothing stored.
- Bad: a key that can be derived again cannot be destroyed, so crypto-shredding (ADR-0026) would be undone. Rejected for that alone.

### Option 4: encrypt whole files

Strongest form: everything at rest is covered by one mechanism, the event log's metadata included.

- Good: widest cover inside the product.
- Bad: the journals are append-only files read by offset, also by incremental backups that compare prefixes (ADR-0073); encrypting them whole changes the log format, recovery and backups. Much larger, and the content in them is already sealed.

## Links

- makes the separate decision ADR-0026 names
- relates to ADR-0008, ADR-0034, ADR-0073, ADR-0124
