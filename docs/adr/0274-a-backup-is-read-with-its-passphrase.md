# ADR-0274: A backup is read with its passphrase alone, also under a master key

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. The maintainer decided on 2026-11-29, asked whether a backup under a master key should need the passphrase and the master key (ADR-0272) or the passphrase alone: the passphrase alone. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then. The open questions below were not settled with the acceptance.
- **Open question:** whether an operator should be able to choose the stricter rule of ADR-0272 for an installation, by a variable.
- **Question checked:** 2026-11

## Context and problem statement

ADR-0272 stores each item's key wrapped under a master key in `keys.wal`. A backup took `keys.wal` as it lies, so a backup made under a master key could only be read with the passphrase *and* the master key. ADR-0272 called that intended — a backup's files must not be a way around the master key — and listed the alternative as an open question.

Its price: losing the master key lost every backup made while it was set. A backup exists for the day something is lost; one that shares its fate with the thing it protects against is of little use on that day.

## Decision drivers

- A backup must be a way back from the loss of the master key.
- A backup is already encrypted with a passphrase (ADR-0034); content inside it needs no second lock.
- The data directory itself must stay unreadable without the master key (ADR-0272).
- No change to the backup's format or to restoring.

## Considered options

1. As ADR-0272: the backup holds the wrapped keys; reading it needs both secrets.
2. The backup takes the keys along as they are, inside its own encryption.
3. The backup wraps the keys under a key derived from its passphrase.

## Decision outcome

Chosen option: **2, the keys as they are, inside the backup's encryption**, because it makes a backup a full way back with one secret and changes nothing in how a backup is written or restored.

- Under a master key, the snapshot a backup is made from holds, in place of the file `keys.wal`, a keys file made in memory: one record with every key as it is and the IDs of the destroyed ones (`keyring.plain`). The backup encrypts it with everything else under its passphrase.
- Restoring writes that file as `keys.wal`. The restored directory opens without a master key; the first start with one wraps the keys again, as for any directory that comes under a master key (ADR-0272).
- Without a master key nothing changes: the snapshot takes the file as it lies.
- An incremental backup (ADR-0073) finds the keys file changed whenever keys were added and takes it whole; it is small.
- This changes ADR-0272 in what a backup holds; the data directory, replacing and taking off a master key, and everything else stand.

### Consequences

- **Positive:** a lost master key costs what was written since the last backup, not everything; restoring needs one secret.
- **Negative / trade-offs accepted:** the passphrase of a backup is now as precious as the master key: whoever holds a backup and its passphrase reads all content, however well the master key is kept. A restored directory lies unprotected on disk until its first start with a master key. And the master key no longer stands between an administrator and the keys: an administrator downloads a backup under a passphrase of their own choosing and reads every key from it, without ever holding the master key. The master key guards the disk and copies of it, not against those who administer the server. All three are stated in the README.
- **Follow-ups / risks to watch:** a file-level copy of the data directory, made outside the product, still needs the master key; the README says which kind of backup this decision is about.

## Pros and cons of the options

### Option 1: both secrets

Strongest form: defence in depth — a leaked passphrase alone reads nothing, and the master key keeps its meaning everywhere content lies.

- Good: strongest confidentiality.
- Bad: the backup dies with the master key. An operator who loses the key file loses the installation and every backup of it.

### Option 2: keys as they are inside the backup

Strongest form: a backup is a sealed container of its own; what protects it is its passphrase, and that is where its protection should be judged.

- Good: one secret restores; no format change.
- Bad: two secrets now each open everything.

### Option 3: wrap under a key from the passphrase

Strongest form: no key is ever written unwrapped, not even inside an encrypted container.

- Good: tidy.
- Bad: it protects against nothing new — whoever has the passphrase opens the container and derives the key — while adding a format and a derivation to maintain.

## Links

- changes ADR-0272 in what a backup holds
- relates to ADR-0034, ADR-0073, ADR-0124
