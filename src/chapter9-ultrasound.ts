import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

export const ultrasoundId = "solid-ultrasound-defects"
export const ultrasoundGroups = {
  steel: "钢",
  aluminum: "铝",
  organic: "有机玻璃",
  defect: "钢中横穿孔定位",
} as const
export const ultrasoundMaterials = ["steel", "aluminum", "organic"] as const

function column(
  id: string,
  label: string,
  unit: string,
  group: keyof typeof ultrasoundGroups,
): MeasurementSpec {
  return { id, label, unit, group: ultrasoundGroups[group], count: 1, minCount: 1, maxCount: 60 }
}

export const ultrasoundExperiment: StructuredExperiment = {
  id: ultrasoundId,
  title: "固体声速测量及内部缺陷检测",
  note: "钢、铝用相邻底面回波间隔测纵波声速，有机玻璃用两厚度法。保持钢标定与横穿孔定位的仪器设置、取点方法一致。分别填写实际读数，选填实测幅度及波形附件。",
  measurements: [
    ...(["steel", "aluminum"] as const).flatMap((material) => [
      column(material + "_thickness_mm", ultrasoundGroups[material] + "试样厚度 d", "mm", material),
      column(material + "_first_bottom_us", "发射至首次底面回波 T₁", "μs", material),
      column(material + "_bottom_interval_us", "相邻底面回波间隔 ΔT", "μs", material),
    ]),
    column("organic_thickness_1_mm", "第一阶梯厚度 d₁", "mm", "organic"),
    column("organic_first_bottom_1_us", "厚度 d₁ 的首个底面回波声时", "μs", "organic"),
    column("organic_thickness_2_mm", "第二阶梯厚度 d₂", "mm", "organic"),
    column("organic_first_bottom_2_us", "厚度 d₂ 的首个底面回波声时", "μs", "organic"),
    column("defect_thickness_mm", "含孔钢块实测厚度 D", "mm", "defect"),
    column("defect_echo_us", "发射至缺陷回波声时", "μs", "defect"),
    {
      ...column("defect_bottom_echo_us", "发射至底面回波声时（未辨认留空）", "μs", "defect"),
      allowBlank: true,
    },
  ],
  parameters: ultrasoundMaterials.map((material, i) => ({
    id: material + "_reference_speed_m_s",
    label: ultrasoundGroups[material] + "纵波参考声速",
    unit: "m/s",
    initial: ["5900", "6320", "2700"][i],
    minExclusive: 0,
  })),
}
