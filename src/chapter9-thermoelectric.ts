import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 1,
  maxCount = 60,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const thermoMaterials = [
  ["constantan", "康铜"],
  ["nichrome", "镍铬"],
  ["n", "N型半导体"],
  ["p", "P型半导体"],
] as const
export const chapter9Thermoelectric: StructuredExperiment[] = [
  {
    id: "thermoelectric-effect",
    title: "热电效应研究实验",
    note: "课程9.10。四种材料分别记录温差电势、两端温度及相应温度下的参考系数，参考值须来自实际课程附录/样品资料，不自动填猜测常数。另记录四定律各电极的实际电势、不同平均温度下的系数、TEG开路及负载数据。电势按相同UAB极性保留正负号。Ph为加热器电输入功率，PL/Ph仅表示系统电输入到电输出比；未测吸热QH时不冒充TEG本征热电效率。LED负载亮度变化在报告观察栏据实记录。",
    measurements: [
      ...["base", "vary"].flatMap((kind) =>
        thermoMaterials.flatMap(([key, name]) => [
          c(
            `${kind}_${key}_hot_c`,
            "高温端温度",
            "℃",
            `${name}：${kind === "base" ? "相对塞贝克系数" : "系数随平均温度变化"}`,
            kind === "base" ? 3 : 5,
          ),
          c(
            `${kind}_${key}_cold_c`,
            "低温端温度",
            "℃",
            `${name}：${kind === "base" ? "相对塞贝克系数" : "系数随平均温度变化"}`,
            kind === "base" ? 3 : 5,
          ),
          c(
            `${kind}_${key}_voltage_uv`,
            "相同电极极性的温差电势",
            "μV",
            `${name}：${kind === "base" ? "相对塞贝克系数" : "系数随平均温度变化"}`,
            kind === "base" ? 3 : 5,
          ),
          c(
            `${kind}_${key}_reference`,
            "该温度的参考塞贝克系数（自填来源）",
            "μV/K",
            `${name}：${kind === "base" ? "相对塞贝克系数" : "系数随平均温度变化"}`,
            kind === "base" ? 3 : 5,
          ),
        ]),
      ),
      ...[
        ["homogeneous", "均质导体"],
        ["conductor", "中间导体"],
        ["electrode", "参考电极"],
      ].flatMap(([key, name]) => [
        c(`law_${key}_hot_c`, "高温端温度", "℃", `${name}定律`, 1),
        c(`law_${key}_cold_c`, "低温端温度", "℃", `${name}定律`, 1),
        c(`law_${key}_ab_uv`, "UAB", "μV", `${name}定律`, 1),
        c(`law_${key}_ac_uv`, "UAC", "μV", `${name}定律`, 1),
        ...(key === "electrode" ? [c("law_electrode_bc_uv", "UBC", "μV", `${name}定律`, 1)] : []),
      ]),
      ...[
        ["t0_c", "T0", "℃"],
        ["t1_c", "T1", "℃"],
        ["t2_c", "T2", "℃"],
        ["e10_uv", "E10", "μV"],
        ["e20_uv", "E20", "μV"],
        ["e21_uv", "E21", "μV"],
      ].map(([id, label, unit]) => c(`law_temperature_${id}`, label, unit, "中间温度定律", 1)),
      c("open_heater_v", "加热器输入电压", "V", "TEG开路电压与加热功率", 30, 3, 100),
      c("open_heater_a", "加热器输入电流", "A", "TEG开路电压与加热功率", 30, 3, 100),
      c("open_voltage_v", "TEG开路电压", "V", "TEG开路电压与加热功率", 30, 3, 100),
      c("load_input_w", "加热器实际输入功率 Ph", "W", "TEG输出伏安与内阻", 12, 3, 100),
      c("load_voltage_v", "输出电压 UL", "V", "TEG输出伏安与内阻", 12, 3, 100),
      c("load_current_a", "输出电流 IL", "A", "TEG输出伏安与内阻", 12, 3, 100),
      c("load_resistance_ohm", "实际负载阻值", "Ω", "TEG输出伏安与内阻", 12, 3, 100),
    ],
    parameters: [
      {
        id: "load_heater_voltage_v",
        label: "负载扫描时加热器设定输入电压",
        unit: "V",
        initial: "30",
        minExclusive: 0,
      },
    ],
  },
]
