import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 1,
  maxCount = 3000,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
const electric = (prefix: string, group: string, count: number, min: number) =>
  [
    ["input_v", "输入Uv有效值", "V"],
    ["sense_mv", "1Ω采样电阻Ui有效值", "mV"],
    ["phase_rad", "Uv/Ui相位差绝对值", "rad"],
    ["load_v", "负载UL有效值", "V"],
    ["monitor_v", "信号源监测有效值", "V"],
  ].map(([k, l, u]) => c(prefix + k, l, u, group, count, min))
export const chapter9Wireless: StructuredExperiment[] = [
  {
    id: "wireless-power",
    title: "磁耦合无线电能传输实验",
    note: "课程9.28。全部电压为有效值；Ui单位mV，经本次采样电阻换电流。主扫描50Ω匹配负载，至少两个距离各≥5频率；保留实际输出功率与折算5Vrms参考源幅度的功率，不把输入视在功率当有功。谐振标记填实际辨识的单峰中心/分裂谷频，平均得f0；各距离f0功率仅在实测扫频内插值且标明。最大功率仅取已测点。分裂双峰另填实际同一距离两峰，按课程含Q修正式算k，不自动将两个最高采样点认双峰；弱耦合未分裂时该表零行。选测变阻负载20–300Ω，固定f0且各距离≥3负载；LED演示原始图和接线附后，不套用纯电阻UL²/R模型。",
    measurements: [
      c("scan_distance_cm", "同轴线圈实际间距d", "cm", "50Ω频距扫描", 55, 10),
      c("scan_frequency_mhz", "实际频率f", "MHz", "50Ω频距扫描", 55, 10),
      ...electric("scan_", "50Ω频距扫描", 55, 10),
      c("marker_distance_cm", "谐振特征来自的实际间距", "cm", "谐振标记", 3),
      c("marker_frequency_mhz", "实际辨识单峰/分裂谷的中心频率", "MHz", "谐振标记", 3),
      c("split_distance_cm", "已确认分裂的实际间距", "cm", "选测分裂双峰", 0, 0, 100),
      c("split_low_mhz", "实际低频峰频率", "MHz", "选测分裂双峰", 0, 0, 100),
      c("split_high_mhz", "实际高频峰频率", "MHz", "选测分裂双峰", 0, 0, 100),
      c("load_distance_cm", "变阻实验实际间距", "cm", "选测变阻负载", 0, 0),
      c("load_frequency_mhz", "实际固定频率（须等于本次f0）", "MHz", "选测变阻负载", 0, 0),
      c("load_resistance_ohm", "实际纯电阻负载RL", "Ω", "选测变阻负载", 0, 0),
      ...electric("load_", "选测变阻负载", 0, 0),
    ],
    parameters: [
      {
        id: "sense_resistance_ohm",
        label: "实际电流采样电阻（课程1Ω）",
        unit: "Ω",
        initial: "1",
        minExclusive: 0,
      },
      {
        id: "matched_load_ohm",
        label: "基础匹配电阻实际值（课程50Ω）",
        unit: "Ω",
        initial: "50",
        minExclusive: 0,
      },
      {
        id: "q1",
        label: "发射回路本次采用Q1（须说明测量/估计）",
        unit: "",
        initial: "10.2",
        minExclusive: 0,
      },
      {
        id: "q2",
        label: "接收回路本次采用Q2（须说明测量/估计）",
        unit: "",
        initial: "10.2",
        minExclusive: 0,
      },
    ],
  },
]
