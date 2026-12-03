import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 3,
  maxCount = 100,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9Resonance: StructuredExperiment[] = [
  {
    id: "ac-resonance",
    title: "交流电路的谐振现象与介电常数",
    note: "课程9.14。串联记录电阻电压， 并联记录LC两端电压；保持信号源幅度和测量定义一致。谐振及两侧半功率频率由实际扫频/加密测量确定，逐项输入，不以离散最大点自动代填。介电仪零位为六次点接触均值加校准值；空气组按C对1/D拟合保留附加电容截距。两种介质分别记录六次厚度/直径及保持频率不变恢复谐振前后千分尺示值，使用小于极板的样片面积修正公式。并联测真空介电常数为选测。",
    measurements: [
      ...["series", "parallel"].flatMap((k, i) => [
        c(k + "_frequency_hz", "实际扫频频率", "Hz", ["串联电阻电压", "并联两端电压"][i], 21, 5),
        c(k + "_voltage_v", "实测电压（统一幅值定义）", "V", ["串联电阻电压", "并联两端电压"][i], 21, 5),
      ]),
      c("contact_mm", "极板刚电接触千分尺示数", "mm", "零位测量", 6, 6, 6),
      c("air_position_mm", "空气组千分尺示数", "mm", "串联介电常数", 6, 6, 6),
      c("air_frequency_hz", "对应串联谐振频率", "Hz", "串联介电常数", 6, 6, 6),
      c("parallel_air_position_mm", "千分尺示数", "mm", "并联介电常数选测", 0, 0),
      c("parallel_air_frequency_hz", "对应并联谐振频率", "Hz", "并联介电常数选测", 0, 0),
      ...["pmma", "ptfe"].flatMap((k, i) => [
        c(k + "_thickness_mm", "厚度", "mm", ["有机玻璃几何测量", "聚四氟乙烯几何测量"][i], 6, 6, 6),
        c(k + "_diameter_mm", "直径", "mm", ["有机玻璃几何测量", "聚四氟乙烯几何测量"][i], 6, 6, 6),
      ]),
    ],
    parameters: [
      ...["series", "parallel"].flatMap((k, i) => [
        { id: k + "_r_ohm", label: ["串联", "并联外接"][i] + "电阻R", unit: "Ω", minExclusive: 0 },
        { id: k + "_l_mh", label: ["串联", "并联"][i] + "电感L", unit: "mH", minExclusive: 0 },
        { id: k + "_c_uf", label: ["串联", "并联"][i] + "电容C", unit: "μF", minExclusive: 0 },
        ...[
          ["f0_hz", "实测谐振频率", "Hz"],
          ["f1_hz", "实测低侧半功率频率", "Hz"],
          ["f2_hz", "实测高侧半功率频率", "Hz"],
        ].map(([id, label, unit]) => ({
          id: k + "_" + id,
          label: ["串联", "并联"][i] + label,
          unit,
          minExclusive: 0,
        })),
      ]),
      ...[
        ["series_total_v", "串联谐振总电压", "V"],
        ["series_ur_v", "串联谐振电阻电压", "V"],
        ["series_ul_v", "串联谐振电感电压", "V"],
        ["series_uc_v", "串联谐振电容电压", "V"],
        ["parallel_loss_ohm", "并联电感实测损耗电阻", "Ω"],
      ].map(([id, label, unit]) => ({ id, label, unit, minExclusive: 0 })),
      { id: "zero_correction_mm", label: "极板零位校准值d0", unit: "mm", initial: "0.010" },
      { id: "plate_diameter_mm", label: "极板实际直径", unit: "mm", initial: "50.0", minExclusive: 0 },
      { id: "dielectric_l_mh", label: "介电仪实际电感", unit: "mH", minExclusive: 0 },
      ...["pmma", "ptfe"].flatMap((k, i) =>
        [
          ["y1_mm", "未放介质时示数Y1"],
          ["y2_mm", "同频恢复谐振后示数Y2"],
          ["fixed_frequency_hz", "保持不变的谐振频率Hz"],
        ].map(([id, label]) => ({
          id: k + "_" + id,
          label: ["有机玻璃", "聚四氟乙烯"][i] + label,
          unit: id.includes("frequency") ? "Hz" : "mm",
          ...(id.includes("frequency") ? { minExclusive: 0 } : {}),
        })),
      ),
    ],
  },
]
