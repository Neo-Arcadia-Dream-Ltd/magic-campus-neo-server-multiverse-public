# Neo Multiverse creator guide

## Try the frozen Studio locally

Use the [Studio build guide](cmd/creator/README.md). Start one Studio instance, open http://127.0.0.1:8787/ and choose a language. Create a test server configuration and add a small asset you have permission to use. Choose Private for personal content. Saving this configuration does not start a hosted world or charge anyone.

## Skill catalog preview

The following workflow describes the platform under development. It requires a connected version of Studio and an authorized Neo server. The frozen build does not include the catalog.

1. Save a skill in your world. Commit the saved revision to the Neo catalog. Leave it Private to use it only on worlds owned by your account.
2. Set a release to Public to let another creator use the original. The catalog lists a name, identifier and revision. It does not offer an editable copy.
3. On the destination world, select a release, choose a compatible skill ID and select PvE, PvP or both. Review the selection before deploying.
4. To change balance, the author saves and publishes another revision. Existing worlds keep the revision they deployed. Switching a release back to Private blocks new deployments by other accounts and leaves existing deployments in place.

Public in the catalog means available to other creators on Neo. It does not publish the skill on GitHub.
