# Phase 3.5A 心理学实验与消融报告 (人工社会模拟)

- 随机种子: `20261224` | 配对样本数: `100` | 模型版本: `3.5A`

## public_failure
- 假设: 公开程度与重要评价者在场增强羞耻与尴尬反应
  - **A_Alone** (n=100): avoid_tendency=0.000±0.000, embarrassment=0.000±0.000, guilt=0.171±0.010, repair_tendency=0.119±0.007, shame=0.051±0.003
  - **B_Strangers** (n=100): avoid_tendency=0.286±0.014, embarrassment=0.340±0.016, guilt=0.169±0.010, repair_tendency=0.000±0.000, shame=0.118±0.009
  - **C_CloseFriends** (n=100): avoid_tendency=0.412±0.018, embarrassment=0.491±0.021, guilt=0.169±0.011, repair_tendency=0.000±0.000, shame=0.152±0.010
  - **D_ImportantEvaluators** (n=100): avoid_tendency=0.519±0.022, embarrassment=0.618±0.026, guilt=0.170±0.011, repair_tendency=0.000±0.000, shame=0.182±0.013

## ideal_self_gap
- 假设: 理想自我差距越大，激活后的失望与自卑感越高
  - **Ideal_0.50** (n=100): disappointment=0.412±0.000, inferiority=0.024±0.003, self_esteem=0.559±0.068
  - **Ideal_0.70** (n=100): disappointment=0.412±0.000, inferiority=0.039±0.003, self_esteem=0.545±0.066
  - **Ideal_0.90** (n=100): disappointment=0.412±0.000, inferiority=0.054±0.003, self_esteem=0.552±0.074
  - **Ideal_1.00** (n=100): disappointment=0.412±0.000, inferiority=0.062±0.004, self_esteem=0.551±0.069

## responsibility_attribution
- 假设: 自身失误引发愧疚/羞耻，他人失误引发怨恨，环境归因责备较低
  - **self_mistake** (n=100): guilt=0.171±0.010, resentment=0.000±0.000, self_resp=0.800±0.000, shame=0.050±0.003
  - **other_mistake** (n=100): guilt=0.000±0.000, resentment=0.000±0.000, self_resp=0.150±0.000, shame=0.002±0.006
  - **env** (n=100): guilt=0.000±0.000, resentment=0.000±0.000, self_resp=0.150±0.000, shame=0.000±0.000
  - **unknown** (n=100): guilt=0.000±0.000, resentment=0.000±0.000, self_resp=0.562±0.006, shame=0.034±0.002

## global_specific_attribution
- 假设: 整体稳定负面归因产生较高羞耻与无助感，可控努力/策略归因保留希望
  - **Global_Stable_LowSE** (n=100): guilt=0.170±0.010, helplessness=0.000±0.000, hope=0.381±0.006, shame=0.051±0.003
  - **Specific_Effort** (n=100): guilt=0.000±0.000, helplessness=0.000±0.000, hope=0.382±0.006, shame=0.033±0.002
  - **Specific_Strategy** (n=100): guilt=0.000±0.000, helplessness=0.000±0.000, hope=0.381±0.006, shame=0.033±0.002

## feedback_source
- 假设: 密友与重要人物的负面评价产生更强心理影响
  - **Stranger** (n=100): humiliation=0.172±0.003, mood_valence=0.005±0.014
  - **Acquaintance** (n=100): humiliation=0.172±0.003, mood_valence=0.004±0.014
  - **CloseFriend** (n=100): humiliation=0.172±0.004, mood_valence=0.003±0.015
  - **Distrusted** (n=100): humiliation=0.172±0.004, mood_valence=0.001±0.012

## shame_repairability
- 假设: 高可修复性使羞耻转向修复与改进，低可修复性转向回避
  - **A_ImmediateRepair** (n=100): avoid_tendency=0.000±0.000, repair_tendency=0.323±0.014, shame=0.118±0.007
  - **B_EffortfulRepair** (n=100): avoid_tendency=0.000±0.000, repair_tendency=0.270±0.012, shame=0.116±0.008
  - **C_Unrepairable** (n=100): avoid_tendency=0.325±0.015, repair_tendency=0.000±0.000, shame=0.117±0.008

## repeated_failure
- 假设: 连续不可控失败降低控制感并产生无助感，后续成功体验可逐步恢复
  - **After_5_Failures** (n=100): helplessness=0.000±0.000, perceived_control=0.560±0.026, self_efficacy=0.719±0.021
  - **After_Recovery** (n=100): helplessness=0.000±0.000, perceived_control=0.595±0.026, self_efficacy=0.755±0.021

## emotional_reactivation
- 假设: 线索触发可重新激活已衰减的羞耻情绪，且冷却机制阻止无限重复触发
  - **Cue_Reactivation** (n=100): cooldown_violation_rate=0.000±0.000, shame_after_cue=0.318±0.001

## individual_difference
- 假设: 同一客观事件在 12 名居民间产生差异化心理反应
  - **林川** (n=1): avoid=0.000±0.000, embarrassment=0.000±0.000, shame=0.000±0.000
  - **陈雨** (n=1): avoid=0.000±0.000, embarrassment=0.000±0.000, shame=0.000±0.000
  - **沈安** (n=1): avoid=0.000±0.000, embarrassment=0.000±0.000, shame=0.000±0.000
  - **苏晴** (n=1): avoid=0.000±0.000, embarrassment=0.000±0.000, shame=0.000±0.000
  - **周然** (n=1): avoid=0.000±0.000, embarrassment=0.000±0.000, shame=0.000±0.000
  - **许言** (n=1): avoid=0.000±0.000, embarrassment=0.000±0.000, shame=0.000±0.000
  - **李默** (n=1): avoid=0.000±0.000, embarrassment=0.000±0.000, shame=0.039±0.000
  - **白露** (n=1): avoid=0.000±0.000, embarrassment=0.000±0.000, shame=0.000±0.000
  - **江野** (n=1): avoid=0.000±0.000, embarrassment=0.000±0.000, shame=0.000±0.000
  - **夏禾** (n=1): avoid=0.000±0.000, embarrassment=0.000±0.000, shame=0.000±0.000
  - **方远** (n=1): avoid=0.000±0.000, embarrassment=0.000±0.000, shame=0.000±0.000
  - **叶青** (n=1): avoid=0.000±0.000, embarrassment=0.000±0.000, shame=0.000±0.000

## meta_emotion
- 假设: 竞争者失败可同时引发幸灾乐祸与二阶道德愧疚
  - **Rival_Failed_MetaEmotion** (n=100): coexistence_rate=1.000±0.000, meta_guilt=0.263±0.000, schadenfreude=0.505±0.000

## ablation
- 假设: 逐项关闭各心理机制以验证其对情绪、冲突与自我学习的独立贡献
  - **Full** (n=100): conflicts=0.000±0.000, guilt=0.368±0.012, self_change=0.006±0.000, shame=0.128±0.009
  - **No_SelfDiscrepancy** (n=100): conflicts=0.000±0.000, guilt=0.368±0.012, self_change=0.006±0.000, shame=0.122±0.009
  - **No_Attribution** (n=100): conflicts=0.000±0.000, guilt=0.231±0.011, self_change=0.004±0.000, shame=0.042±0.002
  - **No_ComplexEmotion** (n=100): conflicts=0.000±0.000, guilt=0.000±0.000, self_change=0.006±0.000, shame=0.000±0.000
  - **No_MetaEmotion** (n=100): conflicts=0.000±0.000, guilt=0.178±0.009, self_change=0.006±0.000, shame=0.128±0.009
  - **No_Mood** (n=100): conflicts=0.000±0.000, guilt=0.368±0.012, self_change=0.006±0.000, shame=0.128±0.009
  - **No_Conflict** (n=100): conflicts=0.000±0.000, guilt=0.368±0.012, self_change=0.006±0.000, shame=0.128±0.009
  - **No_SelfLearning** (n=100): conflicts=0.000±0.000, guilt=0.368±0.012, self_change=0.000±0.000, shame=0.128±0.009

