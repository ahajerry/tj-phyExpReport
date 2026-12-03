import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 0,
  maxCount = 200,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9Telescope: StructuredExperiment[] = [
  {
    id: "telescope-sunspots",
    title: "望远镜原理与太阳黑子观测",
    note: "课程9.39。简易望远镜用实际a<b<c<d（毫米尺、物镜、白屏实像、测微目镜位置），按有限物距公式，不直接以焦距比代替。太阳部分只能用专业太阳望远镜及教师批准的完整太阳滤光/投影系统，普通望远镜不得直接指向太阳观察。日期及小时填实际UTC；输入对应两日0h的L0作跨0°插值，P/B0按课程当日值记录。黑子群中经距西正、纬度北正由本次对准经纬网人工读出；分型代码1A2B3C4D5E6F7G8H9J为人工形态分类。群面积包含最大黑子，不能两者叠加；日缘点不造有限投影修正。源文把πR²归一化称半球单位有因子2差异，报告同时列课程数值与正确半球百万分量，明确标签。无黑子日各列可0行，但须真实日面照片。",
    measurements: [
      ...[
        ["ruler_a_cm", "毫米尺实际位置a", "cm"],
        ["objective_b_cm", "物镜实际位置b", "cm"],
        ["image_c_cm", "白屏实像实际位置c", "cm"],
        ["eyepiece_d_cm", "测微目镜实际位置d", "cm"],
        ["ruler_span_mm", "直接看到的毫米尺刻线长度L", "mm"],
        ["image_divisions", "同时对应的镜中刻线格数e", "格"],
      ].map(([id, l, u]) => c(id, l, u, "简易望远镜", 3, 3)),
      ...[
        ["spot_group_id", "本次黑子群编号", "整数"],
        ["spot_class", "人工形态分类代码1–9", "整数"],
        ["spot_count", "本群本影黑点实际个数", "整数"],
        ["spot_latitude_deg", "面积重心日面纬度（北正）", "°"],
        ["spot_cmd_deg", "面积重心中经距（西正）", "°"],
        ["spot_group_r_mm", "本群重心到日面中心距离", "mm"],
        ["spot_group_area_mm2", "本群投影实际方格面积", "mm²"],
        ["spot_largest_r_mm", "最大黑子重心距日面中心", "mm"],
        ["spot_largest_area_mm2", "本群最大单黑子投影面积", "mm²"],
      ].map(([id, l, u]) => c(id, l, u, "实际太阳黑子群", 3)),
    ],
    parameters: [
      ...(
        [
          ["eyepiece_magnification", "本次测微目镜倍率（课程20）", "", "20"],
          ["observation_year", "实际UTC观测年", "年", null],
          ["observation_month", "实际UTC观测月", "月", null],
          ["observation_day", "实际UTC观测日", "日", null],
          ["observation_ut_hour", "实际UTC小时（含分钟/秒折算）", "h", null],
          ["solar_p_deg", "当日0h日轴方位角P（实际星历来源附后）", "°", null],
          ["solar_b0_deg", "当日0h中心纬度B0", "°", null],
          ["solar_l0_today_deg", "当日0h中心经度L0", "°", null],
          ["solar_l0_next_deg", "次日0h中心经度L0", "°", null],
          ["solar_radius_mm", "本次照片/方格图上的太阳圆半径", "mm", null],
          ["station_k", "本次台站相对数换算系数k", "", "1"],
        ] as const
      ).map(([id, label, unit, initial]) => ({
        id,
        label,
        unit,
        ...(initial ? { initial } : {}),
        ...(["eyepiece_magnification", "solar_radius_mm", "station_k"].includes(id)
          ? { minExclusive: 0 }
          : {}),
      })),
    ],
  },
]
