# Information Isolation & Omniscient Agent Audit

- **Audit Finding & Fix**:
  - `social.RuleBasedSocialDecisionProvider.Decide` previously computed `countShared(in.ObserverLikes, c.Likes)` for visible strangers (`FirstMetAt == 0`). Fixed in `engine/internal/social/decision.go` so `Likes` are only visible after `FirstMetAt > 0 || Familiarity >= 5.0`.
  - `conflict.Manager.OfferApology` strictly isolates `InternalMotivation` from `PerceivedSincerity`.
  - `socialinfo.Manager` maintains per-agent `BeliefRecord`s and blocks unauthorized secret/knowledge reads.
- **Two-World Indistinguishability Test (`TestTwoWorldIndistinguishability`)**:
  - Verified both stranger `Likes` isolation and hidden `B->A` `Affection`/`Attraction` isolation: `P01`'s coordinates, needs, and social decisions remained identical across World A and World B.
