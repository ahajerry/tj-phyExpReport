import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (id: string, label: string, unit: string, group: string, count: number, minCount = 3, maxCount = 60): MeasurementSpec =>
  ({ id, label, unit, group, count, minCount, maxCount })

export const chapter9FluidsOptics: StructuredExperiment[] = [
  {
    id: "rotating-liquid", title: "旋转液体物理特性研究实验",
    note: "课程 9.1。包括高度差法与斜率法测 g、焦距与转速关系、液体粘滞系数四部分。斜率法光束须在 R/√2 处入射。焦距由屏幕焦点位置 x 与屏幕底部到液面顶点的高度差相加；粘度使用各角度下三次转速均值，并包含圆柱底面阻力。各长度字段按表头单位填写。",
    measurements: [
      c("height_rpm", "转速", "r/min", "高度差法测 g", 6), c("height_difference_cm", "最高与最低液面高度差", "cm", "高度差法测 g", 6),
      c("slope_rpm", "转速", "r/min", "斜率法测 g", 8), c("spot_distance_mm", "入射与反射光点距离 BC", "mm", "斜率法测 g", 8),
      c("focus_rpm", "转速", "r/min", "焦距与转速", 12), c("focus_position_mm", "焦点距屏幕底端位置 x", "mm", "焦距与转速", 12), c("focus_offset_mm", "屏幕底端高于液面顶点距离 Δh", "mm", "焦距与转速", 12),
      ...[
        ["twist_deg", "张丝扭转角", "°"], ["viscosity_rpm_1", "转速第 1 次", "r/min"], ["viscosity_rpm_2", "转速第 2 次", "r/min"], ["viscosity_rpm_3", "转速第 3 次", "r/min"],
        ["bucket_radius_mm", "圆桶内半径 R₁", "mm"], ["cylinder_radius_mm", "悬柱半径 R₂", "mm"], ["immersed_length_mm", "圆柱浸入深度 L", "mm"], ["bottom_gap_mm", "圆柱底面到桶底距离 Δz", "mm"],
      ].map(([id, label, unit]) => c(id, label, unit, "粘滞系数", 5)),
    ],
    parameters: [
      { id: "bucket_diameter_cm", label: "测 g 时圆桶内径 D", unit: "cm", minExclusive: 0 },
      { id: "screen_height_mm", label: "水平屏幕距桶底 H", unit: "mm", minExclusive: 0 },
      { id: "liquid_height_mm", label: "静止液面距桶底 h", unit: "mm", min: 0 },
      { id: "wire_modulus_gpa", label: "张丝切变模量 G", unit: "GPa", minExclusive: 0 },
      { id: "wire_radius_mm", label: "张丝半径（不是直径）", unit: "mm", minExclusive: 0 },
      { id: "wire_length_cm", label: "张丝长度 L′", unit: "cm", minExclusive: 0 },
      { id: "temperature_c", label: "液体温度", unit: "°C", minExclusive: -273.15 },
      { id: "reference_g", label: "参考重力加速度", unit: "m/s²", initial: "9.794", minExclusive: 0 },
      { id: "reference_viscosity_pas", label: "该温度液体参考粘度（自行查表）", unit: "Pa·s", minExclusive: 0 },
    ],
  },
  {
    id: "surface-tension", title: "液体表面张力系数的测量实验",
    note: "课程 9.2。按记录单完成吊环、最大气泡、悬滴、旋转滴四种方法。悬滴填写 CAST 的 IFTAV 原始输出，网站不代替 ADSA 轮廓拟合。旋转滴输入图像像素读数及标尺，要求长径比大于 4。吊板、液滴压力上升、停滴为可选测量组，未测保持 0 行。",
    measurements: [
      c("ring_outer_mm", "吊环外径", "mm", "吊环尺寸", 5), c("ring_inner_mm", "吊环内径", "mm", "吊环尺寸", 5),
      c("ring_pull_reading", "拉脱时最大拉力仪表示数", "仪表单位", "吊环拉脱", 5),
      c("bubble_sigma_mn_m", "最大气泡法仪器表面张力读数", "mN/m", "最大气泡压力法", 5),
      c("pendant_sigma_mn_m", "悬滴法仪器 IFTAV 读数", "mN/m", "悬滴法", 5),
      ...[["rotor_radius_px", "气泡圆柱半径", "px"], ["rotor_length_px", "气泡总长", "px"], ["scale_pixels", "标尺对应像素长度", "px"], ["scale_length_mm", "标尺实际长度", "mm"], ["rotor_rpm", "旋转速度", "r/min"]].map(([id,label,unit]) => c(id,label,unit,"旋转滴法",1,1)),
      c("plate_force_mn", "吊板净表面拉力（已扣重力）", "mN", "吊板法（可选，接触角为零且刚接触液面）", 0,0),
      c("plate_perimeter_mm", "吊板润湿周长", "mm", "吊板法（可选，接触角为零且刚接触液面）", 0,0),
      c("drop_pressure_pa", "液滴最大压差（已扣静水压）", "Pa", "液滴压力上升法（可选）", 0,0),
      c("drop_radius_mm", "毛细管半径", "mm", "液滴压力上升法（可选）", 0,0),
      c("sessile_sigma_mn_m", "停滴法仪器表面张力", "mN/m", "停滴法（可选）", 0,0),
      c("sessile_angle_deg", "停滴法仪器接触角", "°", "停滴法（可选）", 0,0),
    ],
    parameters: [
      { id:"water_temperature_c", label:"水温（经验式适用 10–60°C）", unit:"°C", min:10 },
      { id:"room_temperature_c", label:"室温", unit:"°C", minExclusive:-273.15 },
      { id:"calibration_mass_g", label:"传感器标定砝码质量", unit:"g", minExclusive:0 },
      { id:"calibration_reading", label:"挂砝码仪表示数（仪表已归零）", unit:"仪表单位", minExclusive:0 },
      { id:"ring_weight_reading", label:"吊环在空气中的仪表示数", unit:"仪表单位", min:0 },
      { id:"liquid_density_kg_m3", label:"液体密度（对应水温）", unit:"kg/m³", minExclusive:0 },
      { id:"density_difference_kg_m3", label:"旋转滴界面密度差", unit:"kg/m³", minExclusive:0 },
      { id:"gravity_ms2", label:"重力加速度", unit:"m/s²", initial:"9.794", minExclusive:0 },
    ],
  },
  {
    id: "xray-diffraction", title: "X 射线衍射实验",
    note: "课程 9.3。输入 NaCl 三个级次的 Kα、Kβ 峰角和 LiF 的 Kα 峰角，角度为靶台 θ，不是探测器 2θ。无滤片与 Zr 滤片吸收数据分别填写，首行厚度必须为 0，作为各自 I₀。网站计算波长、晶面间距、透射因数、逐点及拟合衰减系数。原始衍射扫描图请附照片。",
    measurements: [
      c("nacl_order", "NaCl 衍射级次", "级", "NaCl 布拉格衍射",3), c("nacl_alpha_deg", "Kα 峰 θ", "°", "NaCl 布拉格衍射",3), c("nacl_beta_deg", "Kβ 峰 θ", "°", "NaCl 布拉格衍射",3),
      c("lif_order", "LiF 衍射级次", "级", "LiF 晶面间距",3), c("lif_alpha_deg", "LiF Kα 峰 θ", "°", "LiF 晶面间距",3),
      ...["bare","zr"].flatMap(prefix => [c(`${prefix}_thickness_mm`,"铝片厚度","mm",prefix === "bare"?"无滤片吸收":"Zr 滤片吸收",7),c(`${prefix}_rate_s`,"计数率（按实际计数时间求平均）","1/s",prefix === "bare"?"无滤片吸收":"Zr 滤片吸收",7)]),
    ],
    parameters: [
      {id:"nacl_lattice_pm",label:"NaCl 晶格常数 a=2d",unit:"pm",initial:"564.02",minExclusive:0},
      {id:"alpha_reference_pm",label:"钼靶 Kα 参考波长",unit:"pm",initial:"71.08",minExclusive:0},
      {id:"beta_reference_pm",label:"钼靶 Kβ 参考波长",unit:"pm",initial:"63.09",minExclusive:0},
    ],
  },
  {
    id:"photoelectric-effect",title:"光电效应和普朗克常量的测定实验",
    note:"课程 9.5。录入五种波长的伏安曲线、电流随光阑和距离变化、截止电压四部分。电流统一填写 ×10⁻¹⁰ A 数值。截止电压保留仪器 UAK 符号，计算使用其绝对值；频率由实填滤片波长求出。使用讲义 e=1.602×10⁻¹⁹ C、h₀=6.626×10⁻³⁴ J·s，以带截距线性回归测 h。",
    measurements:[
      c("iv_voltage_v","阳极—阴极电压 UAK","V","五波长伏安曲线",26,3,500),
      ...["365","404","435","546","577"].map((wave,i) => c(`iv_current_${wave}`,["365.0","404.7","435.8","546.1","577.0"][i]+" nm 电流","×10⁻¹⁰ A","五波长伏安曲线",26,3,500)),
      c("aperture_mm","光阑孔径","mm","电流与光阑孔径",3), c("aperture_current","电流","×10⁻¹⁰ A","电流与光阑孔径",3),
      c("distance_mm","入射距离 L","mm","电流与距离",6), c("distance_current","电流","×10⁻¹⁰ A","电流与距离",6),
      c("cutoff_wavelength_nm","实填滤片波长 λ","nm","截止电压与频率",5),c("cutoff_voltage_v","截止时仪器 UAK 原始读数","V","截止电压与频率",5),
    ],
    parameters:[
      {id:"iv_aperture_mm",label:"伏安曲线所用孔径",unit:"mm",initial:"4",minExclusive:0}, {id:"iv_distance_mm",label:"伏安曲线入射距离",unit:"mm",initial:"400",minExclusive:0},
      {id:"aperture_voltage_v",label:"变光阑实验 UAK",unit:"V",initial:"20"}, {id:"aperture_distance_mm",label:"变光阑实验距离",unit:"mm",initial:"400",minExclusive:0},
      {id:"distance_voltage_v",label:"变距离实验 UAK",unit:"V",initial:"20"}, {id:"distance_aperture_mm",label:"变距离实验孔径",unit:"mm",initial:"4",minExclusive:0},
    ],
  },
]
