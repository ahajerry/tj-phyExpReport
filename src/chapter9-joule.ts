import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"
export const chapter9Joule: StructuredExperiment[] = [
  {
    id: "joule-equivalent",
    title: "电热法测量焦耳热功当量",
    note: "课程9.35。连续加热的实际等间隔时刻和PT1000电压V，通常31点/30min，不把预热1–2min算入记录区间电功。按实际恒流mA求电阻并用课程分度方程0–650℃反解；相邻点温度均值减实际环境温度作为x、ΔT/Δt（秒）作y，带截距拟合散热修正。分别记录始末加热电压/电流，近似恒功率取平均U乘平均I。课程热容参数以J/K计，W/(CmΔT)无量纲参考为1；J/cal表示须再乘4.1868，不将两套单位混用。全部温度、电阻、电气原读数及未修正结果保留。",
    measurements: [
      ...[
        ["time_s", "实际等间隔记录时刻", "s"],
        ["pt_voltage_v", "PT1000恒流下实际电压", "V"],
      ].map(
        ([id, label, unit]): MeasurementSpec => ({
          id,
          label,
          unit,
          group: "连续加热温度",
          count: 31,
          minCount: 5,
          maxCount: 1000,
        }),
      ),
    ],
    parameters: [
      ...(
        [
          ["water_mass_g", "实际水净质量", "g", "210"],
          ["cup_mass_g", "实际铜量热筒质量", "g", null],
          ["heater_capacity_j_k", "加热器/搅拌器总热容", "J/K", "64.35"],
          ["water_c_j_g_k", "采用水比热", "J/(g·K)", "4.18"],
          ["cup_c_j_g_k", "采用铜比热", "J/(g·K)", "0.389"],
          ["pt_current_ma", "PT1000本次实际标准恒流", "mA", "1"],
          ["pt_r0_ohm", "采用PT1000零度电阻", "Ω", "1000"],
          ["ambient_c", "实际稳定环境温度", "℃", null],
          ["heater_start_v", "记录区间开始加热电压", "V", null],
          ["heater_end_v", "记录区间结束加热电压", "V", null],
          ["heater_start_a", "记录区间开始加热电流", "A", null],
          ["heater_end_a", "记录区间结束加热电流", "A", null],
        ] as const
      ).map(([id, label, unit, initial]) => ({
        id,
        label,
        unit,
        ...(initial ? { initial } : {}),
        ...(id !== "ambient_c" ? { minExclusive: 0 } : {}),
      })),
    ],
  },
]
