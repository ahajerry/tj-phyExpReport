import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 3,
  maxCount = 60,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9SpectraMechanics: StructuredExperiment[] = [
  {
    id: "optical-spectrum",
    title: "光谱实验",
    note: "课程 9.6。输入单条汞灯谱线和 LED 谱线的波长—强度扫描，自动寻找峰值和两侧半高交点，计算半高宽与相干长度。氢灯巴尔末线系输入上能级 n、波长和强度，拟合里德伯常数并绘制谱线分布。氢氘位移为可选组，未测保持 0 行；参考 R 使用讲义式(6)下印值，可按课程要求修订。",
    measurements: [
      ...["mercury", "led"].flatMap((k) => [
        c(
          `${k}_wavelength_nm`,
          "扫描波长",
          "nm",
          k === "mercury" ? "汞灯选定单谱线扫描" : "LED 单谱线扫描",
          15,
          5,
          500,
        ),
        c(
          `${k}_intensity`,
          "实测强度",
          "仪器相对单位",
          k === "mercury" ? "汞灯选定单谱线扫描" : "LED 单谱线扫描",
          15,
          5,
          500,
        ),
      ]),
      c("balmer_n", "跃迁上能级 n", "整数", "氢灯巴尔末线系", 6),
      c("balmer_wavelength_nm", "实测谱线波长", "nm", "氢灯巴尔末线系", 6),
      c("balmer_intensity", "实测谱线强度", "仪器相对单位", "氢灯巴尔末线系", 6),
      ...[
        ["isotope_h_nm", "同一跃迁氢波长", "nm"],
        ["isotope_d_nm", "同一跃迁氘波长", "nm"],
        ["nuclear_mass_ratio", "氘核/质子质量比（计算所用假设）", "倍"],
      ].map(([id, label, unit]) => c(id, label, unit, "氢氘同位素位移（可选）", 0, 0)),
    ],
    parameters: [
      {
        id: "reference_rydberg_m_inv",
        label: "参考里德伯常数（讲义印值，可修订）",
        unit: "1/m",
        initial: "10973731.568549",
        minExclusive: 0,
      },
    ],
  },
  {
    id: "trifilar-pendulum",
    title: "三线摆实验",
    note: "课程 9.31。记录悬盘、加圆环、加两圆柱、加圆盘四种配置的总计时，各自填写计时周期数。上、下悬点等边三角形边长分别为 b、a，不是盘半径；R=a/√3、r=b/√3。两圆柱总质量只填写一次，质心间距按讲义 2d=D槽−D小柱 计算，不能把槽直径直接当作 d。",
    measurements: [
      ...[
        ["suspension_diameter_cm", "悬盘直径 D₁"],
        ["vertical_height_cm", "上下盘垂直间距 H"],
        ["lower_side_cm", "下盘三悬点三角形边长 a"],
        ["upper_side_cm", "上盘三悬点三角形边长 b"],
      ].map(([id, label]) => c(id, label, "cm", "悬盘与悬点几何", 3)),
      ...[
        ["ring_inner_cm", "圆环内径"],
        ["ring_outer_cm", "圆环外径"],
        ["disk_diameter_cm", "待测圆盘直径"],
        ["cylinder_diameter_cm", "小圆柱直径"],
        ["groove_diameter_cm", "定位槽直径"],
      ].map(([id, label]) => c(id, label, "cm", "物体几何尺寸", 3)),
      ...[
        ["empty", "空悬盘"],
        ["ring", "悬盘加圆环"],
        ["pair", "悬盘加两圆柱"],
        ["disk", "悬盘加圆盘"],
      ].map(([id, label]) => c(`time_${id}`, label + "累计计时", "s", "累计周期计时", 4)),
    ],
    parameters: [
      ...[
        ["empty", "悬盘质量"],
        ["ring", "圆环质量"],
        ["pair", "两圆柱总质量（不是单个）"],
        ["disk", "待测圆盘质量"],
      ].map(([id, label]) => ({ id: `mass_${id}_g`, label, unit: "g", minExclusive: 0 })),
      ...["empty", "ring", "pair", "disk"].map((id, i) => ({
        id: `cycles_${id}`,
        label: ["空盘", "加圆环", "加两圆柱", "加圆盘"][i] + "累计周期数",
        unit: "周期",
        initial: "10",
        minExclusive: 0,
      })),
      { id: "gravity_ms2", label: "当地重力加速度", unit: "m/s²", initial: "9.794", minExclusive: 0 },
    ],
  },
  {
    id: "cauchy-dispersion",
    title: "正常色散中的科希方程验证",
    note: "课程 9.25。按讲义记录表用外转角法 A=180°−平均α，不套用反射法半角公式。每次记录两位置的双游标读数；角度用十进制度，跨零自动处理。输入 5–7 条谱线的波长、入射方向和最小偏向位置双游标读数，计算折射率及三参数科希拟合。",
    measurements: [
      ...[
        ["apex_1_deg", "第一位置游标1"],
        ["apex_1p_deg", "第一位置游标2"],
        ["apex_2_deg", "第二位置游标1"],
        ["apex_2p_deg", "第二位置游标2"],
      ].map(([id, label]) => c(id, label, "°", "棱镜外转角法测顶角", 3)),
      c("wavelength_nm", "谱线波长", "nm", "最小偏向角与折射率", 6, 5, 7),
      ...[
        ["initial_1_deg", "入射方向游标1"],
        ["initial_2_deg", "入射方向游标2"],
        ["line_1_deg", "最小偏向位置游标1"],
        ["line_2_deg", "最小偏向位置游标2"],
      ].map(([id, label]) => c(id, label, "°", "最小偏向角与折射率", 6, 5, 7)),
    ],
    parameters: [
      { id: "vernier_error_arcmin", label: "单次游标读数误差限（按实际仪器填写）", unit: "角分", min: 0 },
    ],
  },
]
