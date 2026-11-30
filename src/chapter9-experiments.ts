import { chapter9Electrical } from "./chapter9-electrical.ts"
import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"
import { chapter9FluidsOptics } from "./chapter9-fluids-optics.ts"
import { chapter9SpectraMechanics } from "./chapter9-spectra-mechanics.ts"
import { chapter9Environment } from "./chapter9-environment.ts"
import { chapter9VacuumDiode } from "./chapter9-vacuum-diode.ts"
import { chapter9PN } from "./chapter9-pn-junction.ts"
import { chapter9Thermoelectric } from "./chapter9-thermoelectric.ts"
import { chapter9Radiation } from "./chapter9-thermal-radiation.ts"
import { chapter9Film } from "./chapter9-film-conductivity.ts"
import { chapter9Sensors } from "./chapter9-sensors.ts"
import { chapter9Resonance } from "./chapter9-resonance.ts"
import { chapter9Weak } from "./chapter9-weak-signal.ts"
import { chapter9NV } from "./chapter9-nv-center.ts"
import { chapter9Sodium } from "./chapter9-sodium-spectrum.ts"
import { chapter9Bridge } from "./chapter9-bridge-vibration.ts"
import { chapter9Fuel } from "./chapter9-fuel-cell.ts"
import { chapter9Pasco } from "./chapter9-pasco-oscillator.ts"
import { chapter9Holography } from "./chapter9-digital-holography.ts"
import { chapter9Microwave } from "./chapter9-microwave.ts"
import { chapter9Nuclear } from "./chapter9-nuclear.ts"
import { chapter9LiquidCrystal } from "./chapter9-liquid-crystal.ts"
import { chapter9MRI } from "./chapter9-mri.ts"
import { chapter9LiquidUltrasound } from "./chapter9-liquid-ultrasound.ts"
import { chapter9Wireless } from "./chapter9-wireless-power.ts"
import { chapter9Infrared } from "./chapter9-infrared.ts"
import { chapter9Density } from "./chapter9-density.ts"
import { chapter9Doppler } from "./chapter9-doppler.ts"
import { chapter9Dynamics } from "./chapter9-dynamics.ts"
import { chapter9Joule } from "./chapter9-joule.ts"
import { chapter9HeatEngine } from "./chapter9-heat-engine.ts"
import { chapter9Telescope } from "./chapter9-telescope.ts"

function column(id: string, label: string, unit: string, group: string, count: number, minCount = 3, maxCount = 60): MeasurementSpec {
  return { id, label, unit, group, count, minCount, maxCount }
}
const trials = (prefix: string, label: string, group: string) => Array.from({ length: 5 }, (_, i) =>
  column(`${prefix}_${i + 1}`, `${label}第 ${i + 1} 次`, "s", group, 6))

export const chapter9Experiments: StructuredExperiment[] = [
  ...["solid-ultrasound", "solid-ultrasound-advanced"].map((id): StructuredExperiment => ({
    id, title: `固体声速测量及内部缺陷检测（${id === "solid-ultrasound" ? "9.4" : "9.43"}）`,
    note: "课程 9.4 与 9.43 的同套讲义。钢用相邻底面回波间隔测纵波声速，有机玻璃用两种厚度的一次回波时间之差消除系统延时。钢试块标定的平均声速和系统延时用于横穿孔定位。注意回波间隔不等于第二次回波的绝对时刻；保持探头和仪器设置一致。",
    measurements: [
      column("steel_thickness_mm", "钢试样厚度 d", "mm", "钢：低衰减材料", 3),
      column("steel_first_us", "发射至第一次底面回波 t₁", "μs", "钢：低衰减材料", 3),
      column("steel_interval_us", "相邻底面回波间隔 t₂", "μs", "钢：低衰减材料", 3),
      column("organic_thickness_1_mm", "有机玻璃厚度 d₁", "mm", "有机玻璃：高衰减材料", 3),
      column("organic_thickness_2_mm", "有机玻璃厚度 d₂", "mm", "有机玻璃：高衰减材料", 3),
      column("organic_first_1_us", "d₁ 对应一次回波 t₁", "μs", "有机玻璃：高衰减材料", 3),
      column("organic_first_2_us", "d₂ 对应一次回波 t₂", "μs", "有机玻璃：高衰减材料", 3),
      column("defect_thickness_mm", "含孔试块厚度", "mm", "钢中横穿孔定位", 3, 1),
      column("defect_echo_us", "发射至缺陷回波时刻", "μs", "钢中横穿孔定位", 3, 1),
      column("bottom_echo_us", "发射至底面回波时刻", "μs", "钢中横穿孔定位", 3, 1),
    ],
    parameters: [
      { id: "steel_reference_ms", label: "钢纵波参考声速", unit: "m/s", initial: "5900", minExclusive: 0 },
      { id: "organic_reference_ms", label: "有机玻璃纵波参考声速", unit: "m/s", initial: "2700", minExclusive: 0 },
    ],
  })),
  {
    id: "string-vibration", title: "弦线振动研究实验",
    note: "课程 9.44。完成共振频率与波腹数、弦长、张力、线密度的四组关系测量。弦长用 cm、线密度用 g/m、张力用 kgf；按讲义 1 kgf=9.8 N 换算。前三组使用同一根弦线，变弦长、张力、线密度时波腹数固定为 1。每根弦线的最大张力须按实际标签填写。",
    measurements: [
      column("mode_number", "波腹数 n", "个", "共振频率与波腹数", 5),
      column("mode_frequency_hz", "共振频率", "Hz", "共振频率与波腹数", 5),
      column("length_cm", "两劈尖间弦长", "cm", "共振频率与弦长", 5),
      column("length_frequency_hz", "共振频率（n=1）", "Hz", "共振频率与弦长", 5),
      column("tension_kgf", "张力", "kgf", "共振频率与张力", 5),
      column("tension_frequency_hz", "共振频率（n=1）", "Hz", "共振频率与张力", 5),
      column("density_g_m", "弦线线密度", "g/m", "共振频率与线密度", 6),
      column("density_max_kgf", "该弦线标签最大张力", "kgf", "共振频率与线密度", 6),
      column("density_frequency_hz", "共振频率（n=1）", "Hz", "共振频率与线密度", 6),
    ],
    parameters: [
      { id: "common_density_g_m", label: "前三组共同线密度", unit: "g/m", minExclusive: 0 },
      { id: "common_tension_kgf", label: "波腹数、弦长两组共同张力", unit: "kgf", minExclusive: 0 },
      { id: "common_max_kgf", label: "前三组弦线标签最大张力", unit: "kgf", minExclusive: 0 },
      { id: "mode_length_cm", label: "变波腹数组固定弦长", unit: "cm", minExclusive: 0 },
      { id: "tension_length_cm", label: "变张力组固定弦长", unit: "cm", minExclusive: 0 },
      { id: "density_length_cm", label: "变线密度组固定弦长", unit: "cm", minExclusive: 0 },
      { id: "density_tension_kgf", label: "变线密度组固定张力", unit: "kgf", minExclusive: 0 },
    ],
  },
  {
    id: "simple-pendulum", title: "单摆实验",
    note: "课程 9.30。固定摆长：按不同摆角各记录五次双周期 2T，拟合 2T 对 sin²(θ/2) 并外推至零摆角。改变摆长：按悬点至球心的总摆长各记录五次单周期 T，拟合 T² 对 L。两种方法分别计算重力加速度及相对上海参考值的百分差。",
    measurements: [
      column("angle_deg", "摆角 θ", "°", "固定摆长，改变摆角（双周期 2T）", 6),
      ...trials("angle_time", "双周期 2T", "固定摆长，改变摆角（双周期 2T）"),
      column("length_m", "总摆长 L（悬点至球心）", "m", "小摆角，改变摆长（单周期 T）", 6),
      ...trials("length_time", "单周期 T", "小摆角，改变摆长（单周期 T）"),
    ],
    parameters: [
      { id: "string_length_m", label: "固定摆长实验的摆线长 L₁", unit: "m", minExclusive: 0 },
      { id: "ball_radius_m", label: "摆球半径 r", unit: "m", minExclusive: 0 },
      { id: "small_angle_deg", label: "改变摆长实验的摆角（小于 3°）", unit: "°", minExclusive: 0 },
      { id: "reference_g", label: "参考重力加速度", unit: "m/s²", initial: "9.794", minExclusive: 0 },
    ],
  },
  {
    id: "metal-specific-heat", title: "金属比热容的测定",
    note: "课程 9.37。输入完整降温曲线（混合前、混合中、混合后）及混合起止时刻；起止时刻必须对应实测点，两侧各至少三个点。系统拟合两侧冷却直线，用梯形积分及等面积法求修正时刻和混合前后温度，再按混合法计算。分别测铜、铝时请各生成一份报告。",
    measurements: [
      column("time_s", "采样时刻 t", "s", "完整温度—时间曲线", 15, 8, 500),
      column("temperature_c", "水温 T", "°C", "完整温度—时间曲线", 15, 8, 500),
    ],
    parameters: [
      { id: "container_mass_g", label: "量热器内筒（含搅拌器）质量", unit: "g", minExclusive: 0 },
      { id: "metal_mass_g", label: "金属块质量", unit: "g", minExclusive: 0 },
      { id: "total_mass_g", label: "内筒、水与金属块总质量", unit: "g", minExclusive: 0 },
      { id: "metal_initial_c", label: "金属块初温 T₁（室温）", unit: "°C", minExclusive: -273.15 },
      { id: "mix_start_s", label: "混合开始时刻", unit: "s", min: 0 },
      { id: "mix_end_s", label: "混合结束时刻", unit: "s", min: 0 },
      { id: "water_heat_j_gk", label: "水的比热容", unit: "J/(g·K)", initial: "4.19", minExclusive: 0 },
      { id: "container_heat_j_gk", label: "内筒比热容", unit: "J/(g·K)", initial: "0.900", minExclusive: 0 },
      { id: "reference_heat_j_gk", label: "待测金属的参考比热容", unit: "J/(g·K)", minExclusive: 0 },
    ],
  },
  {
    id: "metal-thermal-expansion", title: "金属热膨胀系数测量实验",
    note: "课程 9.38。输入各温度平衡点的设定温度、实测温度与千分表读数，含基准点共默认八行。首个平衡点为 T₀、l₀；计算 ΔT、ΔL，带截距线性拟合 ΔL 对 ΔT，由 α=k/L₀ 求线膨胀系数。讲义紫铜参考值为 1.66×10⁻⁵/°C、棒长 500 mm。",
    measurements: [
      column("set_temperature_c", "设定温度", "°C", "各温度平衡点", 8),
      column("temperature_c", "实测温度", "°C", "各温度平衡点", 8),
      column("indicator_mm", "千分表读数", "mm", "各温度平衡点", 8),
    ],
    parameters: [
      { id: "initial_length_mm", label: "金属棒初始长度 L₀", unit: "mm", initial: "500", minExclusive: 0 },
      { id: "reference_alpha", label: "参考线膨胀系数", unit: "1/°C", initial: "1.66e-5", minExclusive: 0 },
    ],
  },
  ...chapter9FluidsOptics,
  ...chapter9SpectraMechanics,
  ...chapter9Environment,
  ...chapter9VacuumDiode,
  ...chapter9PN,
  ...chapter9Thermoelectric,
  ...chapter9Radiation,
  ...chapter9Film,
  ...chapter9Sensors,
  ...chapter9Resonance,
  ...chapter9Weak,
  ...chapter9NV,
  ...chapter9Sodium,
  ...chapter9Bridge,
  ...chapter9Fuel,
  ...chapter9Pasco,
  ...chapter9Holography,
  ...chapter9Microwave,
  ...chapter9Nuclear,
  ...chapter9LiquidCrystal,
  ...chapter9MRI,
  ...chapter9LiquidUltrasound,
  ...chapter9Wireless,
  ...chapter9Infrared,
  ...chapter9Density,
  ...chapter9Doppler,
  ...chapter9Dynamics,
  ...chapter9Joule,
  ...chapter9HeatEngine,
  ...chapter9Telescope,
  ...chapter9Electrical,
]
