import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 1,
  maxCount = 100,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9Holography: StructuredExperiment[] = [
  {
    id: "digital-holography",
    title: "数字全息实验",
    note: "课程9.21。逐段记录物光/参考光长度和该段实际折射率（空气近似1），同时给几何总长和ΣnL。CCD中心为原点、法向为+z、传感器横向为x，填两束入射前最后基准点的x/z坐标cm（z须负），两束同高时求实际夹角和横向载频。离面几何须另附三维测量，不能硬套二维公式。相机像素/裁剪数和实际记录、再现距离均须确认；中值/维纳设置填实际软件值。按顺序上传四张真实图：记录全息图、菲涅尔再现、中值结果、维纳结果，再附签字记录；不会用示例图补缺。",
    measurements: [
      c("object_segment_cm", "物光各实际传播段长度", "cm", "物光路径", 4),
      c("object_refractive_index", "各段采用折射率（空气近似1）", "", "物光路径", 4),
      c("reference_segment_cm", "参考光各实际传播段长度", "cm", "参考路径", 4),
      c("reference_refractive_index", "各段采用折射率（空气近似1）", "", "参考路径", 4),
      c("fringe_span_pixels", "实际相邻同类条纹跨越总像素距离", "px", "选测条纹周期核对", 0, 0, 100),
      c("fringe_period_count", "跨越的完整条纹周期数（非条纹条数）", "整数", "选测条纹周期核对", 0, 0, 100),
    ],
    parameters: [
      ...(
        [
          ["object_last_x_cm", "物光最后基准点x", "cm", null],
          ["object_last_z_cm", "物光最后基准点z（传播前，负值）", "cm", null],
          ["reference_last_x_cm", "参考光最后基准点x", "cm", null],
          ["reference_last_z_cm", "参考光最后基准点z（负值）", "cm", null],
          ["wavelength_nm", "实际激光波长", "nm", "632.8"],
          ["pixel_x_um", "相机实际横向像素间距", "μm", "4.4"],
          ["pixel_y_um", "相机实际纵向像素间距", "μm", "4.4"],
          ["crop_columns", "实际裁剪后列数M", "px", "1200"],
          ["crop_rows", "实际裁剪后行数N", "px", "1200"],
          ["recording_distance_m", "实际物面至记录面距离", "m", null],
          ["reconstruction_distance_m", "软件采用再现距离", "m", null],
          ["median_window", "软件实际中值奇数窗口边长（未做填0）", "px", null],
          ["wiener_setting", "软件实际维纳参数0–100（原始含义见软件）", "原始参数", null],
        ] as const
      ).map(([id, label, unit, initial]) => ({
        id,
        label,
        unit,
        ...(initial ? { initial } : {}),
        ...(!id.includes("last_") && !["median_window", "wiener_setting"].includes(id)
          ? { minExclusive: 0 }
          : {}),
      })),
    ],
  },
]
