import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount: number,
  maxCount = 3000,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9Pasco: StructuredExperiment[] = [
  {
    id: "pasco-oscillator",
    title: "PASCO受迫振动实验",
    note: "课程9.20，独立于已有波尔共振。十个自由振动时刻按每半周期记录，逐差五个半周期差再乘2/5得T。质量/直径按实际g/mm，静态挂码转角用rad。四种磁铁距离各输入完整阻尼角位移时间序列，拟合指数衰减正弦并保留背景；幅频输入实际Capstone曲线，峰仅按已测点诊断。频率搜索范围及β上限须涵盖实际阻尼振荡，用于避免多周期拟合误收局部极值；相频组为选测，同相位特征的盘/驱动时刻需正确配对。",
    measurements: [
      c("free_half_times_s", "逐半周期同一相位交替特征时刻", "s", "自由振动逐差", 10, 10, 10),
      ...[6, 5, 4, 3].flatMap((g) => [
        c(`gap${g}_time_s`, "实际阻尼时间", "s", `约${g}mm阻尼波形`, 301, 12),
        c(`gap${g}_angle_rad`, "实际盘角位移（带符号）", "rad", `约${g}mm阻尼波形`, 301, 12),
        c(`gap${g}_drive_hz`, "实际驱动频率", "Hz", `约${g}mm幅频`, 51, 5),
        c(`gap${g}_amplitude_rad`, "实际稳定角振幅", "rad", `约${g}mm幅频`, 51, 5),
      ]),
      c("phase_gap_code", "对应名义磁铁距离3/4/5/6", "编码", "相频选测", 0, 0, 1000),
      c("phase_frequency_hz", "实际驱动频率", "Hz", "相频选测", 0, 0, 1000),
      c("phase_driver_time_s", "驱动同相位特征时刻", "s", "相频选测", 0, 0, 1000),
      c("phase_disk_time_s", "盘同相位特征滞后时刻", "s", "相频选测", 0, 0, 1000),
    ],
    parameters: [
      ...(
        [
          ["disk_mass_g", "铝盘实际质量", "g", null],
          ["disk_diameter_mm", "铝盘实际直径", "mm", null],
          ["pulley_diameter_mm", "传感器滑轮实际直径", "mm", null],
          ["calibration_mass_g", "静态挂码实际质量", "g", "20"],
          ["calibration_angle_rad", "挂码前后实际角位移增量幅度", "rad", null],
          ["gravity_ms2", "采用重力加速度", "m/s²", "9.8"],
          ["sample_rate_hz", "实际角传感器采样率", "Hz", "50"],
          ["fit_frequency_min_hz", "阻尼拟合频率搜索下限", "Hz", null],
          ["fit_frequency_max_hz", "阻尼拟合频率搜索上限", "Hz", null],
          ["fit_beta_max_s", "阻尼拟合β搜索上限", "1/s", null],
        ] as const
      ).map(([id, label, unit, initial]) => ({
        id,
        label,
        unit,
        ...(initial ? { initial } : {}),
        minExclusive: 0,
      })),
      ...[6, 5, 4, 3].map((g) => ({
        id: `gap${g}_actual_mm`,
        label: `名义${g}mm的实测磁铁距离`,
        unit: "mm",
        initial: String(g),
        minExclusive: 0,
      })),
    ],
  },
]
