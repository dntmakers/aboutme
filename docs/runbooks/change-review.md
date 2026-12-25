# Review of assistant changes

Status: **floor not assigned**. The floor is the first release that carries
review of resume writes. This runbook covers the production flag-off deploy,
floor activation, flag enablement and what rollback means. It extends
[the production runbook](production.md), which owns the shared deploy, rollback
and release-fence mechanics. The
[proposal contract](../design/proposal-contract.md) owns the behavior.

## Before enabling

Set the flag only when all of these hold for the capable tag:

- Its images are published and verified.
- The tracked floor in `deploy/vn/scripts/fence.sh` names it
  ([tracked floor](../design/release-floors.md#tracked-floor)).
- `deploy-host.sh` and `operation-account.sh` in that tag refuse
  `CHANGE_REVIEW_ENABLED=true` below the floor.

## Enablement

The flag needs no secret. Follow the
[release-fence order](production.md#passkey-release-fence): deploy the capable
tag with `CHANGE_REVIEW_ENABLED=false`, prove it healthy, activate the floor,
then set `CHANGE_REVIEW_ENABLED=true` in `/etc/aboutme/flags.env` and redeploy
the same tag. A failed redeploy leaves the floor raised; fix forward with a
capable tag.

Check on a fictional resume, with its review setting on and a connected
assistant:

1. Ask the assistant to change the headline. Confirm the resume and its public
   page keep the old value and the editor shows one pending change.
2. Accept it. Confirm the resume and the public page show the new value.
3. Propose again, edit the same field by hand, and confirm the change shows as
   stale, cannot be accepted and can be dismissed.
4. Propose again, revoke the assistant, and confirm the pending change is gone.
5. Confirm no log line holds a proposed value.

## Flag off

Setting `CHANGE_REVIEW_ENABLED=false` and redeploying makes assistant writes
save at once again and hides the owner routes. Stored proposals stay, stay in
the account export and expire after 14 days. They show again if the flag returns
within that time.

## Rollback

The release ships with the flag off, so a rollback below it is safe until the
fence is raised. Once raised, `deploy.sh --rollback` below the floor is refused
([the release fence](production.md#passkey-release-fence)): an older image saves
an assistant's write without asking, against the owner's setting. Rolling back
below the release is a forward fix or privileged administration, not a supported
rollback.
