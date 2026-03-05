# Restic Runner

Rather simple script to run create new restic repositories and run backups,
designed to be used with minio or other S3 like storage.

The purpose of this tool is to standardize creating new buckets and repositories.

## Infrastructure

Restic runner will store its data in S3 buckets.
Currently this is configured to use garage.
However any S3 backend should work with little modification.

To keep sensitive information off the machine directly,
Restic will pull secrets from OpenBao.

### Common Data

Store common data in openbao at path: `/kv/common/restic`

* AWS_ENDPOINT - s3.example.net
* AWS_ACCESS_KEY_ID - Restic Key ID
* AWS_SECRET_ACCESS_KEY - Restic Secret Key

```bash
# Note: to generate a key (in docker):
docker exec garage /garage key create my-key
```

### Repository Specific Data

OpenBao will create an entry automatically in `/kv/{hostname}/restic`
with the KEY of `RESTIC_SECRET` which will contain
the repository secret required to unlock the repository.

## Installing

Copy the binary `restic-runner` to `/usr/local/bin/`

Review `restic-runner.service` and copy this file to `/etc/systemd/system/restic-runner.service`

Review `restic-runner.timer` and copy this file to `/etc/systemd/restic-runner.timer`

Then start the service as follows:

```bash
sudo systemctl daemon-reload
sudo systemctl start restic-runner.service
sudo systemctl start restic-runner.timer
```

## Permissions

### Systemd

When running from systemd it is expected you provide a user
with read access to the entire file system (root).

### CLI

When running as a cli tool you may provide
any user with `tss` (TPM) group access.

## Credentials

Write your passwords to the credstore (see `env.json`)

```bash
# write your repository password
cat env.json | NO_COLOR=1 jq "." -c | \
    sudo systemd-creds encrypt --tpm2-device=auto - /etc/credstore/restic_secret.cred

# if you need to get these credentials back out again
sudo systemd-creds decrypt /etc/credstore/restic_secret.cred | jq
# > {RESTIC_SECRET: "...", AWS_SECRET_ACCESS_KEY: "...", ...}
```

## Instructions

```bash
# check environment is setup correctly
restic-runner checkhealth

# create a new bucket and repository
restic-runner init

# running generic restic commands
eval $(restic-runner env) restic [options]

# other useful commands can be run with
restic-runner --help
```
