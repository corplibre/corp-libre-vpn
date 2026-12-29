# IKEv2 / N3IWF UE stack

| Directory | Origin | License |
|---|---|---|
| `src` | [free5gc/n3iwue](https://github.com/free5gc/n3iwue) at `c512b77`, changed by corp-libre | Apache-2.0 (`src/LICENSE`) |
| `ursp` | corp-libre | Apache-2.0 (`ursp/LICENSE`, `ursp/NOTICE`) |

Upstream files that were changed start with a "Modified by corp-libre" line. New files are under `src/cmd/libn3iwf`, `src/internal/{dataplane,eaptls,uepolicy}`, `src/internal/security/card.go` and `src/pkg/ike/eaptls.go`.
The upstream files `internal/gre`, `internal/vrf` and `pkg/ike/xfrm` were removed.

## free5gc/ike is not stored here

[free5gc/ike](https://github.com/free5gc/ike) has no license file, so its source is not redistributed in this repository.
`fetch-ike.sh` gets v1.2.1 through the Go module proxy into `src/third_party/ike` (ignored by git) and applies one local change.
Builds that contain it are for internal testing only until the license is settled.
