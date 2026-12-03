import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (id: string, label: string, unit: string, group: string, count = 9): MeasurementSpec => ({
  id,
  label,
  unit,
  group,
  count,
  minCount: 3,
  maxCount: 100,
})
const temperatures = [
  ["rtd", "RTD", "电阻", "Ω"],
  ["ptc", "PTC", "电阻", "Ω"],
  ["ntc", "NTC", "电阻", "Ω"],
  ["diode", "PN结（恒流1mA）", "原始电压", "V"],
  ["lm35", "LM35（仅大于0℃）", "原始电压", "mV"],
  ["ad590", "AD590", "串联电阻压降", "V"],
  ["couple", "热电偶", "放大后电压", "mV"],
  ["pile", "红外热电堆", "放大后电压", "mV"],
]
export const chapter9Sensors: StructuredExperiment[] = [
  {
    id: "sensor-characteristics",
    title: "传感器特性综合实验",
    note: "课程9.13。保留单/半/全桥加减砝码、双向电容位移及八种温度传感器。各温度组填实际可达温度，不补未测点；PTC/NTC用0或1显式选择至少三个线性段点。全量程输出A填实际额定输出跨度（V），用于非线性和迟滞归一化。AD590填串联电阻实测Ω；热电偶/热电堆原始mV为放大后值，分别按实际增益还原。红外参考温度由NTC阻值计算。共振/LabVIEW等拓展保留实际附件，不虚构波形。",
    measurements: [
      c("bridge_mass_g", "砝码质量（不含已调零托盘）", "g", "三种应变桥加减载"),
      ...["single", "half", "full"].flatMap((key, i) => [
        c(key + "_up_v", ["单桥", "半桥", "全桥"][i] + "加砝码电压", "V", "三种应变桥加减载"),
        c(
          key + "_down_v",
          ["单桥", "半桥", "全桥"][i] + "减砝码电压（按同质量对应）",
          "V",
          "三种应变桥加减载",
        ),
      ]),
      ...["left", "right"].flatMap((key, i) => [
        c(key + "_x_mm", ["左移", "右移"][i] + "实际位移", "mm", key + "电容位移", 11),
        c(key + "_u_v", "原始输出电压", "V", key + "电容位移", 11),
      ]),
      ...temperatures.flatMap(([key, label, value, unit]) => [
        c(key + "_temperature_c", label + "实际温度", "℃", label + "温度记录", key === "lm35" ? 14 : 17),
        c(key + "_output", value, unit, label + "温度记录", key === "lm35" ? 14 : 17),
        ...(["ptc", "ntc"].includes(key)
          ? [c(key + "_fit", "选为线性段1/不选0", "编码", label + "温度记录", 17)]
          : []),
      ]),
    ],
    parameters: [
      ...["single", "half", "full"].map((key, i) => ({
        id: key + "_fullscale_v",
        label: ["单桥", "半桥", "全桥"][i] + "实际满量程输出跨度A",
        unit: "V",
        minExclusive: 0,
      })),
      {
        id: "ad590_resistance_ohm",
        label: "AD590实际串联电阻",
        unit: "Ω",
        initial: "10000",
        minExclusive: 0,
      },
      { id: "couple_reference_c", label: "热电偶冷端实测温度", unit: "℃" },
      { id: "couple_gain", label: "热电偶实际电压增益", unit: "倍", initial: "100", minExclusive: 0 },
      { id: "pile_gain", label: "热电堆实际电压增益", unit: "倍", initial: "100", minExclusive: 0 },
      { id: "pile_reference_ohm", label: "红外热电堆参考端NTC实测电阻", unit: "Ω", minExclusive: 0 },
      { id: "pile_r25_ohm", label: "参考端NTC在25℃标称电阻", unit: "Ω", initial: "10000", minExclusive: 0 },
      { id: "pile_beta_k", label: "参考端NTC材料常数β", unit: "K", initial: "3970", minExclusive: 0 },
    ],
  },
]
