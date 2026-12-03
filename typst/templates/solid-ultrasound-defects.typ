#import "base.typ": *
#let names = (steel: "钢", aluminum: "铝", organic: "有机玻璃", defect: "钢中横穿孔")
#let materials = ("steel", "aluminum", "organic")
#let reading(key, i) = text(report.fields.at(ix(key, i), default: "").clusters().join("\u{200b}"))
#let points(key) = range(1, count(key) + 1)
#let timeline(events, interval: false) = block(width: 100%, height: if interval { 43pt } else { 24pt })[
  #place(top + left, dy: 4pt, line(length: 95%, stroke: 0.5pt))
  #for (position, label) in events {
    place(top + left, dx: position, line(end: (0pt, 8pt), stroke: 0.8pt))
    place(top + left, dx: position, dy: 10pt, text(size: 8pt, label))
  }
  #if interval {
    place(top + left, dx: 36%, dy: 26pt, line(length: 34%, stroke: 0.4pt))
    for tick in (36%, 70%) { place(top + left, dx: tick, dy: 23pt, line(end: (0pt, 6pt), stroke: 0.4pt)) }
    place(top + left, dx: 44%, dy: 30pt, text(size: 8pt)[相邻间隔 $Delta T$])
  }
]
#let records-data = report.at("ultrasoundRecords", default: (:))
#let group-settings(group) = {
  let settings = records-data.at("settings", default: (:)).at(group, default: (:))
  let labels = (software: "采集软件", comparisonLevelV: "比较电平/V", pickMethod: "取点方法", timeGateUs: "声时读取起点/μs", amplitudeGateUs: "幅度读取起点/μs", note: "备注")
  for (key, label) in labels {
    let value = settings.at(key, default: "")
    if value != "" { [#label：#text(value) #h(6pt)] }
  }
}
#let measurements(keys, headers, count-key) = report-table(
  size: 8*tpt, inset: 3*tpt, header: ([序号], ..headers),
  rows: points(count-key).map(i => (str(i), ..keys.map(key => reading(key, i)))),
)
#show: report-layout
#cover()
#section[实验目的与装置]
使用超声仪、探头、耦合剂和测厚工具测定钢、铝和有机玻璃的纵波声速与系统延时。用相同设置标定的钢声速与延时定位含孔钢块中的反射界面。铝为本班加测的低衰减材料。
#section[声时读取方法（示意）]
#subsection[钢与铝：相邻底面回波]
#timeline(((0%, [发射原点 0]), (36%, [首次底波 $T_1$]), (70%, [相邻第二次底波])), interval: true)
相邻底波间隔 $Delta T$ 等于第二次与第一次绝对声时之差。纵波声速 $c=2000 d / Delta T$，系统延时 $tau=T_1-Delta T$。
#subsection[有机玻璃：同种材料的两个厚度]
#timeline(((0%, [发射原点 0]), (42%, [厚度一的首次底波 $T(d_1)$])))
#timeline(((0%, [发射原点 0]), (23%, [厚度二的首次底波 $T(d_2)$])))
每次声时均从发射算起。$c=2000 (d_1-d_2)/(T(d_1)-T(d_2))$，$tau=T(d_1)-2000 d_1/c$。厚度与声时须成对记录。
#subsection[钢中横穿孔：从发射起点读时]
#timeline(((0%, [发射原点 0]), (36%, [缺陷回波]), (70%, [底面回波（可缺失）])))
孔深 $x=(T_"孔"-overline(tau)_"钢") overline(c)_"钢"/2000$。若辨认到底波，用其声时代入同式反算试块厚度。以上示意不代表实测波形。
#section[数据记录与处理]
#for material in ("steel","aluminum") {
  subsection(names.at(material) + "：低衰减法")
  group-settings(material)
  measurements(("_thickness_mm", "_first_bottom_us", "_bottom_interval_us", "_speed", "_delay").map(suffix => material + suffix),
    ([厚度/mm], [首底波/μs], [相邻间隔/μs], [声速/(m/s)], [延时/μs]), material + "_thickness_mm")
}
#subsection[有机玻璃：两厚度法]
#group-settings("organic")
#measurements(("organic_thickness_1_mm","organic_first_bottom_1_us","organic_thickness_2_mm","organic_first_bottom_2_us","organic_speed","organic_delay"),
  ([$d_1$/mm], [$T(d_1)$/μs], [$d_2$/mm], [$T(d_2)$/μs], [声速/(m/s)], [延时/μs]), "organic_thickness_1_mm")
#subsection[含孔钢块：逐测点定位]
#measurements(("defect_thickness_mm","defect_echo_us","defect_bottom_echo_us","defect_depth_mm","bottom_thickness_mm","bottom_error_percent"),
  ([实测厚度/mm], [缺陷声时/μs], [底波声时/μs], [反射深度/mm], [反算厚度/mm], [厚度百分差/%]), "defect_echo_us")
底波未辨认的测点仅给孔深，厚度百分差为反算与实测厚度之差的绝对值除以实测厚度，再乘以 100%。
#section[三种材料纵波声速及系统延时汇总]
#let uncert(material, field) = {
  let key = material + "_" + field + "_sem"
  if key in report.fields { mf(key) } else { [重复次数不足] }
}
#report-table(size: 8*tpt, inset: 3*tpt,
  header: ([材料], [平均声速/(m/s)], [声速均值 $u_A$/(m/s)], [参考声速/(m/s)], [百分差/%], [平均延时/μs], [延时均值 $u_A$/μs]),
  rows: materials.map(m => (names.at(m), mf(m+"_speed_mean"), uncert(m,"speed"), mf(m+"_reference_speed_m_s"), mf(m+"_error_percent"), mf(m+"_delay_mean"), uncert(m,"delay"))))
声速百分差为实测均值与参考值之差的绝对值除以参考值，再乘以 100%。重复测量的均值 A 类标准不确定度只反映重复性。
#section[缺陷定位结论]
钢的标定平均声速为 #mf("steel_speed_mean") m/s，系统延时为 #mf("steel_delay_mean") μs。定位使用两者的未修约值。各测点从入射面到反射界面的深度如下：
#points("defect_echo_us").map(i => [测点 #i：#reading("defect_depth_mm", i) mm]).join([，])。
单次声时及单一幅度无法确定孔径或孔轴中心深度。
#let echoes = records-data.at("echoes", default: ())
#if echoes.len() > 0 {
  let labels = (firstBottom: "首次底波", secondBottom: "相邻第二次底波", bottomD1: "厚度一首底波", bottomD2: "厚度二首底波", defect: "缺陷回波", bottom: "底面回波")
  subsection[实测回波记录]
  report-table(size: 8*tpt, header: ([测量组], [测点], [回波类型], [实测幅度/V], [附页图片编号], [备注]),
    rows: echoes.map(e => (names.at(e.group), str(e.row), labels.at(e.kind), e.at("amplitudeV", default: ""), str(e.at("attachment", default: "")), e.at("note", default: ""))))
}
#section[误差讨论与思考题]
厚度读数、耦合层、探头压力、比较电平和取点方法会影响结果。钢标定与定位应使用同一套设置。声时读取起点和幅度读取起点属于采集参数；系统延时由测量数据求出。
+ 如何减小随机误差？
+ 如何测量仪器系统延时？
+ 如何用超声法测量缺陷尺寸？可讨论扫描方法、声束范围和参考试块。
#reflection()
#records()
