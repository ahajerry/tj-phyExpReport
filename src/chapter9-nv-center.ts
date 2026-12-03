import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count = 30,
  minCount = 5,
  maxCount = 1000,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9NV: StructuredExperiment[] = [
  {
    id: "nv-center",
    title: "金刚石NV色心量子计算实验",
    note: "课程9.16。CW双共振频率从实际局部谷值读出，不按2.87GHz默认代填。两源拉比同相极值时刻按顺序填写，跨过的整数周期编号另录，用t对编号拟合周期；π/2、π宽度为校准建议，实际回波/DJ使用宽度另填。DJ只在明确的回波时间窗相对实际基线判方向，低于阈值标未分辨，不按DJ编号预填函数类型。T2选测用完整自由演化总时间t，按A exp[−(t/T2)²]+B三参数拟合；功率拓展只用同一共振的实测周期。",
    measurements: [
      c("cw_frequency_mhz", "实际扫描频率", "MHz", "连续波", 51),
      c("cw_signal_mv", "实际荧光探测电压", "mV", "连续波", 51),
      ...["mw1", "mw2"].flatMap((k, i) => [
        c(k + "_rabi_time_ns", "实际脉冲持续时间", "ns", `MW${i + 1}拉比曲线`, 51),
        c(k + "_rabi_signal_mv", "实际信号", "mV", `MW${i + 1}拉比曲线`, 51),
        c(
          k + "_peak_order",
          "同相极值整数周期编号（允许跨周期）",
          "整数",
          `MW${i + 1}拉比周期标记`,
          4,
          3,
          30,
        ),
        c(k + "_peak_time_ns", "对应同相极值实际时刻", "ns", `MW${i + 1}拉比周期标记`, 4, 3, 30),
        c(k + "_echo_time_ns", "扫描演化时间（按实际导出轴）", "ns", `MW${i + 1}回波曲线`, 31),
        c(k + "_echo_signal_mv", "实际回波信号", "mV", `MW${i + 1}回波曲线`, 31),
      ]),
      ...[1, 2, 3, 4].flatMap((i) => [
        c(`dj${i}_time_ns`, "实际输出时间", "ns", `DJ${i}回波`, 31),
        c(`dj${i}_signal_mv`, "实际探测输出", "mV", `DJ${i}回波`, 31),
      ]),
      c("power_dbm", "同源实测微波功率", "dBm", "拉比频率功率拓展（选测）", 0, 0, 50),
      c("power_period_ns", "实测拉比周期", "ns", "拉比频率功率拓展（选测）", 0, 0, 50),
      c("t2_total_time_ns", "完整自由演化总时间t（非单臂τ）", "ns", "T2拓展（选测）", 0, 0, 1000),
      c("t2_signal_mv", "实际回波包络信号", "mV", "T2拓展（选测）", 0, 0, 1000),
    ],
    parameters: [
      { id: "cw_minus_mhz", label: "CW低频局部谷共振频率", unit: "MHz", minExclusive: 0 },
      { id: "cw_plus_mhz", label: "CW高频局部谷共振频率", unit: "MHz", minExclusive: 0 },
      { id: "cw_power_dbm", label: "CW实际功率", unit: "dBm" },
      { id: "cw_cycles", label: "CW实际循环次数", unit: "次", minExclusive: 0 },
      ...["mw1", "mw2"].flatMap((k, i) =>
        [
          ["rabi_power_dbm", "拉比实际功率", "dBm"],
          ["rabi_cycles", "拉比累加次数", "次"],
          ["echo_power_dbm", "回波实际功率", "dBm"],
          ["echo_cycles", "回波累加次数", "次"],
          ["echo_half_ns", "回波实际π/2脉冲宽度", "ns"],
          ["echo_pi_ns", "回波实际π脉冲宽度", "ns"],
          ["echo_baseline_mv", "回波实际基线", "mV"],
        ].map(([id, label, unit]) => ({ id: k + "_" + id, label: `MW${i + 1}` + label, unit })),
      ),
      ...[
        ["dj_window_start_ns", "DJ共同回波判别窗起点", "ns"],
        ["dj_window_end_ns", "DJ共同回波判别窗终点", "ns"],
        ["dj_threshold_mv", "DJ实测噪声判别阈值幅度", "mV"],
        ["dj_mw1_power_dbm", "DJ实际MW1功率", "dBm"],
        ["dj_mw2_power_dbm", "DJ实际MW2功率", "dBm"],
        ["dj_cycles", "DJ实际累加次数", "次"],
      ].map(([id, label, unit]) => ({ id, label, unit })),
      ...[1, 2, 3, 4].map((i) => ({ id: `dj${i}_baseline_mv`, label: `DJ${i}实际基线`, unit: "mV" })),
    ],
  },
]
