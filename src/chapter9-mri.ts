import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 1,
  maxCount = 200,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9MRI: StructuredExperiment[] = [
  {
    id: "mri",
    title: "核磁共振检测、弛豫与成像实验",
    note: "课程9.26。四类FID状态各记录一次实际SF/O1，代码1原始振荡、2偏共振、3接近共振、4共振；SF为MHz，O1为Hz，不能直接相加。共振状态只提供近似场强，不从零频振荡给出精确共振判定。CPMG填实际各回波时间与包络，IR填实际延迟及保留符号/幅值信号，模式和平台必须确认；默认不把图中时间当T2/T1。成像记录本次真实图和采集参数，不在网页生成仿真图冒充实测。讲义项目2–4操作另参实验室手册，需在附件保留本次实际序列、拟合区间和仪器设置。",
    measurements: [
      c("fid_state", "实际FID状态代码1–4", "整数", "四状态FID", 4, 4, 4),
      c("fid_sf_mhz", "实际主频SF", "MHz", "四状态FID", 4, 4, 4),
      c("fid_o1_hz", "实际频率偏移O1", "Hz", "四状态FID", 4, 4, 4),
      c("t2_echo_ms", "CPMG实际回波中心时间（非回波间隔）", "ms", "CPMG包络", 8, 5, 500),
      c("t2_amplitude", "该回波实际包络幅值", "原始单位", "CPMG包络", 8, 5, 500),
      c("t1_delay_ms", "IR实际反转恢复延迟TI", "ms", "IR恢复", 10, 5, 500),
      c("t1_signal", "IR实际信号（相位符号或幅值按模式）", "原始单位", "IR恢复", 10, 5, 500),
    ],
    parameters: [
      { id: "proton_gamma_mhz_t", label: "本次采用质子γ/(2π)（须核对定义）", unit: "MHz/T", minExclusive: 0 },
      { id: "fid_p90_us", label: "本次90°硬脉冲宽度P1", unit: "μs", minExclusive: 0 },
      { id: "fid_tr_ms", label: "FID实际重复时间TR", unit: "ms", minExclusive: 0 },
      { id: "fid_sample_khz", label: "实际采样率SW（以本机定义确认）", unit: "kHz", minExclusive: 0 },
      { id: "fid_points", label: "每次实际采样点数TD", unit: "整数", minExclusive: 0 },
      { id: "fid_averages", label: "实际累加次数NS", unit: "整数", minExclusive: 0 },
      { id: "ir_mode", label: "IR信号模式1相位校正有符号，2幅值（理想η模型）", unit: "1/2", initial: "1" },
      {
        id: "ir_inversion_factor",
        label: "IR采用反转系数η（理想180°为2）",
        unit: "",
        initial: "2",
        minExclusive: 0,
      },
      { id: "relax_min_ms", label: "T1/T2搜索下限", unit: "ms", minExclusive: 0 },
      { id: "relax_max_ms", label: "T1/T2搜索上限", unit: "ms", minExclusive: 0 },
      { id: "image_tr_ms", label: "本次成像TR", unit: "ms", minExclusive: 0 },
      { id: "image_te_ms", label: "本次成像TE", unit: "ms", min: 0 },
      { id: "image_fov_x_mm", label: "本次横向视场FOV", unit: "mm", minExclusive: 0 },
      { id: "image_fov_y_mm", label: "本次纵向视场FOV", unit: "mm", minExclusive: 0 },
      { id: "image_columns", label: "实际重建矩阵列数", unit: "整数", minExclusive: 0 },
      { id: "image_rows", label: "实际重建矩阵行数", unit: "整数", minExclusive: 0 },
      { id: "image_slice_mm", label: "本次实际层厚", unit: "mm", minExclusive: 0 },
    ],
  },
]
