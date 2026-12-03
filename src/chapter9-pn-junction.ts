import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 3,
  maxCount = 500,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const pnLedCurrents = [5, 10, 30, 60, 100, 150, 200, 250, 300]
export const chapter9PN: StructuredExperiment[] = [
  {
    id: "pn-junction",
    title: "半导体 PN 结温度特性研究实验",
    note: "课程9.9。硅管电流按记录表 ×10⁻⁷ A 输入，四温度电压均为V；恒流降温组按实际记录温度排序。LED标定按每行温度录入九个电流档的电压，单位mV；表6额外列出的15mA档单独选测，未测保持0行。300mA标定可显式选择线性或二次模型，用于同电流的照度和热阻测温，仅在实测标定区间内反演。脉冲四模式保留实际电压及表面温度，不把表面温度直接当结温。原文把10μs分别称周期和窄脉宽，需核对实际脉冲设置。",
    measurements: [
      c("si_current_e7", "硅管电流", "×10⁻⁷ A", "硅管四温度伏安特性", 14),
      ...["room", "30", "50", "80"].map((k, i) =>
        c(
          `si_voltage_${k}_v`,
          ["室温", "30℃组", "50℃组", "80℃组"][i] + "正向电压",
          "V",
          "硅管四温度伏安特性",
          14,
        ),
      ),
      c("si_temperature_c", "恒流降温实测温度", "℃", "硅管恒流温度特性", 9, 3, 60),
      c("si_temperature_voltage_v", "正向电压", "V", "硅管恒流温度特性", 9, 3, 60),
      c("duty_time_min", "从接通起时间", "min", "LED占空比与直流对比", 11, 11, 11),
      ...["1000", "100", "50", "dc"].flatMap((k) => [
        c(
          `duty_${k}_v`,
          `${k === "dc" ? "直流" : "1:" + k} 正向电压`,
          "V",
          "LED占空比与直流对比",
          11,
          11,
          11,
        ),
        c(
          `duty_${k}_c`,
          `${k === "dc" ? "直流" : "1:" + k} 表面温度`,
          "℃",
          "LED占空比与直流对比",
          11,
          11,
          11,
        ),
      ]),
      c("led_temperature_c", "热平衡实测标定温度", "℃", "LED温度—电流标定矩阵", 10, 4, 30),
      ...pnLedCurrents.map((ma) =>
        c(`led_${ma}_mv`, `${ma} mA 的正向电压`, "mV", "LED温度—电流标定矩阵", 10, 4, 30),
      ),
      c("led15_temperature_c", "实测温度", "℃", "记录表6的15mA选测", 0, 0, 30),
      c("led15_mv", "15mA正向电压", "mV", "记录表6的15mA选测", 0, 0, 30),
      c("light_time_s", "从直流接通起时间", "s", "300mA结温与照度", 10),
      c("light_voltage_v", "实际正向电压", "V", "300mA结温与照度", 10),
      c("light_lux", "固定几何位置照度", "lx", "300mA结温与照度", 10),
      c("light_surface_c", "实际表面温度", "℃", "300mA结温与照度", 10),
      c("thermal_voltage_v", "稳态正向电压", "V", "300mA稳态热阻", 1, 1, 30),
      c("thermal_reference_c", "指定参考点稳态温度", "℃", "300mA稳态热阻", 1, 1, 30),
    ],
    parameters: [
      ...["room", "30", "50", "80"].map((k, i) => ({
        id: `si_temperature_${k}_c`,
        label: ["室温伏安组实测温度", "30℃伏安组实测温度", "50℃伏安组实测温度", "80℃伏安组实测温度"][i],
        unit: "℃",
        ...(i ? { initial: String([0, 30, 50, 80][i]) } : {}),
      })),
      { id: "si_ideality", label: "硅管品质因子 n（模型假设）", unit: "", initial: "1", minExclusive: 0 },
      { id: "si_constant_ua", label: "硅管降温组恒定驱动电流", unit: "μA", initial: "100", minExclusive: 0 },
      {
        id: "led_model",
        label: "300mA测温模型：1线性，2二次（须核对残差）",
        unit: "编码",
        initial: "1",
        minExclusive: 0,
      },
      { id: "pulse_width_us", label: "实际窄脉冲宽度（核对设备，非周期）", unit: "μs", minExclusive: 0 },
      {
        id: "heat_fraction",
        label: "电功率转热比例（讲义近似）",
        unit: "",
        initial: "0.85",
        minExclusive: 0,
      },
    ],
  },
]
