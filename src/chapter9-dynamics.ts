import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 1,
  maxCount = 10000,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9Dynamics: StructuredExperiment[] = [
  {
    id: "smart-cart-dynamics",
    title: "智能小车动力学组合实验",
    note: "课程9.34。预备匀速段保留实际t/x/v/a。牛顿实验代码1同车变拉力，2同挂码变车质量，每类至少3试次，各试次≥4个连续选用t/x/力点；用位置二次系数的2倍求a、实际力均值求T，不把砝码重力直接当车拉力。固定挂码时张力会随a变化，a对1/M仅为课程近似图，需结合实测张力判断。碰撞代码1弹性2粘连3反冲，每类至少3试次，每试次碰撞前/后各≥3实际速度点，阶段0未选、1前、2后，全部原始点仍保存。弹簧按三种实际总车质量及同相位峰跨越周期，静态代码1两侧双簧2单簧A3单簧B4同侧并联，每种≥3点。未做原始振动长序列可零行并上传实际Capstone截图；不伪造现场波形。",
    measurements: [
      ...[
        ["pre_time_s", "实际时间", "s"],
        ["pre_position_m", "实际位置", "m"],
        ["pre_velocity_m_s", "仪器实际速度", "m/s"],
        ["pre_acceleration_m_s2", "仪器实际加速度", "m/s²"],
      ].map(([id, l, u]) => c(id, l, u, "预备匀速记录", 6, 3)),
      ...[
        ["newton_kind", "代码1变拉力2变车质量", "整数"],
        ["newton_trial", "本类实际试次编号", "整数"],
        ["newton_cart_kg", "实际小车及所加质量M", "kg"],
        ["newton_hanger_kg", "实际挂码盘与砝码总质量", "kg"],
        ["newton_time_s", "实际采样时刻", "s"],
        ["newton_position_m", "实际位置", "m"],
        ["newton_force_n", "力传感器原始牵引力", "N"],
        ["newton_use", "拟合选用1/0（单连续区间）", "0/1"],
      ].map(([id, l, u]) => c(id, l, u, "牛顿原始序列", 40, 24)),
      ...[
        ["collision_kind", "代码1弹性2粘连3反冲", "整数"],
        ["collision_trial", "本类实际试次编号", "整数"],
        ["collision_red_kg", "红车实际质量（含端部附件）", "kg"],
        ["collision_blue_kg", "蓝车实际质量（含端部附件）", "kg"],
        ["collision_time_s", "两车同步实际时刻", "s"],
        ["collision_red_m_s", "红车实际有符号速度", "m/s"],
        ["collision_blue_m_s", "蓝车实际有符号速度", "m/s"],
        ["collision_phase", "阶段0未选1碰撞前2碰撞后", "0/1/2"],
      ].map(([id, l, u]) => c(id, l, u, "碰撞完整记录", 54, 54)),
      c("osc_cart_kg", "振动小车含挂钩/配重实际总质量", "kg", "振动周期", 3, 3, 30),
      c("osc_first_s", "首个同相位峰实际时刻", "s", "振动周期", 3, 3, 30),
      c("osc_last_s", "末个同相位峰实际时刻", "s", "振动周期", 3, 3, 30),
      c("osc_periods", "两个峰之间完整周期数", "整数", "振动周期", 3, 3, 30),
      c("static_layout", "静态弹簧代码1/2/3/4", "整数", "静态劲度", 20, 12),
      c("static_position_m", "静止时实际位移（同布局统一零位）", "m", "静态劲度", 20, 12),
      c("static_force_n", "同方向外部保持拉力实际值", "N", "静态劲度", 20, 12),
      c("wave_cart_kg", "本组振动实际总车质量", "kg", "选测完整振动波形", 0, 0),
      c("wave_time_s", "实际时间", "s", "选测完整振动波形", 0, 0),
      c("wave_position_m", "实际位置", "m", "选测完整振动波形", 0, 0),
    ],
    parameters: [
      { id: "force_zero_n", label: "本次牵引/静态外力传感器实测零点", unit: "N" },
      {
        id: "spring_effective_total_kg",
        label: "两根弹簧本次采用有效质量总和（未评估填0并说明）",
        unit: "kg",
        initial: "0",
        min: 0,
      },
      { id: "reference_cart_kg", label: "同质量变拉力时电子天平实测车质量", unit: "kg", minExclusive: 0 },
    ],
  },
]
