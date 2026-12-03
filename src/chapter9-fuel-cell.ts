import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (id: string, label: string, unit: string, group: string, count: number): MeasurementSpec => ({
  id,
  label,
  unit,
  group,
  count,
  minCount: 3,
  maxCount: 200,
})
export const chapter9Fuel: StructuredExperiment[] = [
  {
    id: "fuel-cell",
    title: "燃料电池综合特性实验",
    note: "课程9.19。包括电解制氢、燃料电池极化及光伏特性；所有输入为实际稳定读数。电解电流A、燃料电池电压mV电流mA、太阳能电压V电流mA，不混用单位。制氢体积由实际初末刻度相减，理论按讲义F=96500C/mol、22.4L及273.16K温度基准。压差和水汽分压可填实测值，默认0表示按讲义简化，不能自动假定已校正。燃料效率按恒流稳定供气估计，利用率超过1时标记模型不适用。最大功率只取已测点，不虚构曲线峰值。",
    measurements: [
      ...[
        ["electro_current_a", "电解池实际输入电流", "A"],
        ["electro_voltage_v", "实际输入电压", "V"],
        ["electro_time_s", "对应体积变化实际时间", "s"],
        ["electro_initial_ml", "气塔初始氢气刻度", "mL"],
        ["electro_final_ml", "气塔结束氢气刻度", "mL"],
      ].map(([id, l, u]) => c(id, l, u, "电解池与法拉第定律", 5)),
      c("fuel_voltage_mv", "燃料电池实际输出电压", "mV", "燃料电池极化", 19),
      c("fuel_current_ma", "实际输出电流", "mA", "燃料电池极化", 19),
      c("solar_voltage_v", "太阳能电池实际输出电压", "V", "太阳能电池特性", 15),
      c("solar_current_ma", "实际输出电流", "mA", "太阳能电池特性", 15),
    ],
    parameters: [
      { id: "gas_temperature_c", label: "气体实际温度", unit: "℃" },
      { id: "ambient_pressure_kpa", label: "实测当地绝对大气压", unit: "kPa", minExclusive: 0 },
      { id: "gas_head_kpa", label: "实测气压减大气压的液柱压差（按讲义忽略填0）", unit: "kPa", initial: "0" },
      {
        id: "gas_vapor_kpa",
        label: "实际水汽分压（按讲义忽略填0，不自动查表）",
        unit: "kPa",
        initial: "0",
        min: 0,
      },
      {
        id: "fuel_supply_current_ma",
        label: "测燃料电池时实际稳定电解电流",
        unit: "mA",
        initial: "300",
        minExclusive: 0,
      },
      { id: "fuel_voc_mv", label: "燃料电池实测开路电压", unit: "mV", minExclusive: 0 },
      { id: "solar_voc_v", label: "太阳能电池实测开路电压", unit: "V", minExclusive: 0 },
      { id: "solar_isc_ma", label: "太阳能电池实测短路电流", unit: "mA", minExclusive: 0 },
    ],
  },
]
