import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 6,
  maxCount = 100,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9LiquidUltrasound: StructuredExperiment[] = [
  {
    id: "liquid-ultrasound",
    title: "液体声速和声衰减的测量",
    note: "课程9.27脉冲反射法。清水、50%甘油、75%甘油各从近底向上20个实际位置，位置读数须沿距离增大方向且偶数个≥6，同一底面一次反射的到达时刻μs、峰峰幅值mV；禁止混用发射或反射块内部回波。同一组量程、增益和界面保持不变。前后半段逐差，传播距离是位移的2倍；声衰减Np/cm与dB/cm用声压幅比20log换算。若拟合法选0只给原始图及逐差结果，选1另给带截距拟合。自选液体可零行，做时给实际温度及独立声速参考。",
    measurements: [
      ...[
        ["water", "清水"],
        ["glycerol50", "50%甘油"],
        ["glycerol75", "75%甘油"],
        ["custom", "自选液体"],
      ].flatMap(([key, label]) => [
        c(
          key + "_position_mm",
          label + "实际升降位置读数",
          "mm",
          label,
          key === "custom" ? 0 : 20,
          key === "custom" ? 0 : 6,
        ),
        c(
          key + "_arrival_us",
          "同一底面一次反射实际到达时刻",
          "μs",
          label,
          key === "custom" ? 0 : 20,
          key === "custom" ? 0 : 6,
        ),
        c(
          key + "_amplitude_mv",
          "该回波实际峰峰值",
          "mV",
          label,
          key === "custom" ? 0 : 20,
          key === "custom" ? 0 : 6,
        ),
      ]),
    ],
    parameters: [
      ...[
        ["water", "清水"],
        ["glycerol50", "50%甘油"],
        ["glycerol75", "75%甘油"],
        ["custom", "自选液体"],
      ].flatMap(([key, label]) => [
        {
          id: key + "_start_c",
          label: label + "实际起始温度（自选未做填0）",
          unit: "℃",
          ...(key === "custom" ? { initial: "0" } : {}),
        },
        {
          id: key + "_end_c",
          label: label + "实际结束温度（自选未做填0）",
          unit: "℃",
          ...(key === "custom" ? { initial: "0" } : {}),
        },
      ]),
      {
        id: "instrument_delta_mm",
        label: "位置仪器误差限Δ（讲义0.01）",
        unit: "mm",
        initial: "0.01",
        minExclusive: 0,
      },
      { id: "fit_enabled", label: "选测拟合法1执行0未做", unit: "0/1", initial: "0" },
      {
        id: "custom_reference_m_s",
        label: "自选液体独立声速参考（未做填0）",
        unit: "m/s",
        initial: "0",
        min: 0,
      },
    ],
  },
]
