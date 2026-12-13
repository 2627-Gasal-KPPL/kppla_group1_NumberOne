# Deploy myITS-v2

The demo runs at [cli.boysteven.com](https://cli.boysteven.com/). Caddy terminates HTTPS and forwards browser sessions to `ttyd`, which starts a fresh myITS-v2 process for each connection. Use the fictional accounts in the [README](../README.md).

The web terminal displays the current FRS draft with `schedule draft`. To save the draft as a file on your own computer, run the local CLI and use `frs export schedule.txt`. The CLI uses the service's `MYITS_BIND_ADDRESS` environment variable to disable file exports in web sessions.

## Release a change

Open a pull request to `staging` and check the `build` job. Promote the reviewed changes through a pull request from `staging` to `prod`. A push to `prod` runs the Go tests, builds a Linux AMD64 binary from `./src`, and smoke-tests that exact binary. The deployment job then streams the artifact over SSH, verifies its checksum, and updates the active release.

Pull requests can run the build job. Pushes to feature branches and `staging` do not trigger this workflow. Failed builds cannot reach the deployment job.

## VPS setup

- Create the `myits-deploy` system user with a locked password and no administrative privileges. Create `/opt/myits-v2/releases` and `/opt/myits-v2/state` with that user as owner and mode `0755`.
- Install `deploy/myits-v2-release` as the root-owned executable `/usr/local/libexec/myits-v2-release`. In the deploy user's `authorized_keys`, prefix the CI public key with `restrict,command="/usr/local/libexec/myits-v2-release"`. Keep the authorized keys file owned by root.
- Set up the GitHub Actions `production` environment with a deployment branch policy for `prod`. Set `VPS_SSH_PRIVATE_KEY` as an environment secret and `VPS_SSH_HOST` and `VPS_SSH_KNOWN_HOSTS` as environment variables. The known-hosts entry should name the SSH host and contain its verified Ed25519 public host key.
- Install Ubuntu's `ttyd` package and `deploy/myits-v2-terminal.service` in `/etc/systemd/system/`. Set `MYITS_BIND_ADDRESS` in `/etc/myits-v2/web-terminal.env` to the private bridge address reachable by the Caddy container. Add a Caddy vhost for `cli.boysteven.com` with `reverse_proxy` to that address on port 7681. Validate and reload Caddy. After the first binary is deployed, run `sudo systemctl daemon-reload` and `sudo systemctl enable --now myits-v2-terminal`.

## Verify and roll back

Run `sudo systemctl status myits-v2-terminal` and `readlink /opt/myits-v2/state/current`. In the web terminal, run `help`, sign in as Boy, select `EF234304 EF234305`, run `frs plan`, and view `schedule draft`. The draft should include `EF234304-A` and `EF234305-B`.

Each release is kept under `/opt/myits-v2/releases/<commit>`. To restore the previous release, run `sudo -u myits-deploy /usr/local/libexec/myits-v2-release rollback` on the VPS and repeat the smoke test in a new browser tab. There is no previous release until a second version has been deployed. Existing sessions continue to use the binary they started with.
