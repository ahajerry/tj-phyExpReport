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
export const chapter9Environment: StructuredExperiment[] = [
  {
    id: "environmental-noise",
    title: "环境噪声测量及统计分析",
    note: "课程 9.7。A 测点按慢档、A 计权每隔 5 s 连续读取 300 个声级，按采集顺序输入；L10/L50/L90 取降序第 30/150/270 个读数，不进行分位数插值。同时输入距离衰减测点的 Leq，及昼间同一声功能区等大网格的测点坐标、Leq 和测量时长。坐标使用自选本地原点与同一米制坐标系，分布图只标实际测点，不补造地图或插值。限值按本次课程指定值填写。前后校准差必须小于 0.5 dB。",
    measurements: [
      c(
        "traffic_level_db",
        "A 测点瞬时 A 声级（按采集顺序）",
        "dB(A)",
        "交通噪声 300 次原始读数",
        300,
        300,
        300,
      ),
      c("distance_edge_m", "距道路边界距离", "m", "B 测点距离衰减", 5),
      c("distance_leq_db", "实测等效 A 声级", "dB(A)", "B 测点距离衰减", 5),
      c("grid_x_m", "测点本地横坐标", "m", "昼间区域等大网格普查", 15),
      c("grid_y_m", "测点本地纵坐标", "m", "昼间区域等大网格普查", 15),
      c("grid_leq_db", "网格中心实测等效 A 声级", "dB(A)", "昼间区域等大网格普查", 15),
      c("grid_duration_s", "该点实际测量时长", "s", "昼间区域等大网格普查", 15),
    ],
    parameters: [
      { id: "vehicle_count", label: "A 测点同次 25 min 观察车流总数", unit: "辆", min: 0 },
      { id: "traffic_edge_m", label: "A 测点距道路边界距离", unit: "m", initial: "0.2", min: 0 },
      { id: "lane_center_offset_m", label: "道路边界至所取车道中心距离", unit: "m", minExclusive: 0 },
      {
        id: "distance_duration_s",
        label: "B 测点每点实际连续测量时长",
        unit: "s",
        initial: "1200",
        minExclusive: 0,
      },
      { id: "grid_limit_db", label: "本次昼间声功能区比较限值（按课程指定）", unit: "dB(A)" },
      ...["traffic", "grid"].flatMap((key, i) =>
        ["before", "after"].map((when, j) => ({
          id: `calibration_${key}_${when}_db`,
          label: ["交通噪声", "区域普查"][i] + ["测前", "测后"][j] + "声校准器读数",
          unit: "dB",
        })),
      ),
    ],
  },
]
