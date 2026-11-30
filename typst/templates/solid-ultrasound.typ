#import "base.typ": *

// Permit long original decimal strings to wrap inside their own table cell.
#let reading(key, i) = text(report.fields.at(ix(key, i), default: "").clusters().join("\u{200b}"))
#let result(key) = {
  let raw = report.fields.at(key, default: "")
  let parts = raw.split(regex("[eE]"))
  if parts.len() == 2 { $#text(parts.at(0)) times 10^(#text(str(int(parts.at(1)))))$ }
  else { text(raw) }
}

#show: report-layout
#cover()
#section[实验目的]
利用脉冲回波法测量钢和有机玻璃的纵波速度，标定系统延时，并定位钢试块内的横穿孔缺陷。课程 9.4 与 9.43 使用相同讲义和数据处理方法。
#section[实验原理]
低衰减材料厚度为 $d$，发射至首次底面回波时间 $t_1=2d/c+tau$，相邻两次底面回波的间隔 $t_2=2d/c$，故 $c=2d/t_2$、$tau=t_1-t_2$。$t_2$ 是间隔，不能填写第二次回波相对发射的绝对时刻。

高衰减材料只读得一次回波时，取同种材料的两种厚度，保持相同系统延时：$c=2(d_1-d_2)/(t_1-t_2)$，$tau=t_1-2d_1/c$。交换两厚度及对应声时的顺序不改变结果。

缺陷回波时刻为 $t_x$ 时，深度 $d_x=(t_x-tau)c/2$。本报告采用钢标定组的未修约平均声速与平均延时定位；另以底面回波反算厚度，检验标定与试块厚度的一致性。输入 mm、微秒，声速内部换算为 m/s。
#section[实验仪器]
超声仪器、超声探头、示波器或采集卡、测量软件、耦合剂、钢试块和有机玻璃试样。
#section[实验内容]
均匀涂抹耦合剂，保持探头垂直、均匀按压，设置测量软件并观察超声接收波形。读取钢的首个底面回波与相邻回波间隔；有机玻璃采用两厚度法。保持钢标定与缺陷测量的仪器、探头设置一致，选择同类脉冲特征点或相同阈值读取声时。保存波形作为原始记录，区分缺陷回波与底面回波。
#section[数据记录与处理]
#subsection[钢：相邻底面回波间隔法]
#report-table(size: 8*tpt,inset: 4*tpt,header: ([厚度/mm], [首回波/微秒], [回波间隔/微秒], [声速/(m/s)], [延时/微秒]),
 rows: range(1,count("steel_thickness_mm")+1).map(i => (reading("steel_thickness_mm",i),reading("steel_first_us",i),reading("steel_interval_us",i),reading("steel_speed",i),reading("steel_delay",i))))
钢平均纵波速度 #result("steel_speed_mean") m/s，均值标准不确定度（仅重复性）#result("steel_speed_sem") m/s；平均系统延时 #result("steel_delay_mean") 微秒，均值标准不确定度 #result("steel_delay_sem") 微秒。
#subsection[有机玻璃：两厚度法]
#report-table(size: 8*tpt,inset: 3*tpt,header: ([$d_1$/mm], [$d_2$/mm], [$t_1$/微秒], [$t_2$/微秒], [声速/(m/s)], [延时/微秒]),
 rows: range(1,count("organic_thickness_1_mm")+1).map(i => (reading("organic_thickness_1_mm",i),reading("organic_thickness_2_mm",i),reading("organic_first_1_us",i),reading("organic_first_2_us",i),reading("organic_speed",i),reading("organic_delay",i))))
有机玻璃平均纵波速度 #result("organic_speed_mean") m/s，均值标准不确定度（仅重复性）#result("organic_speed_sem") m/s。
#subsection[钢试块横穿孔定位]
#report-table(size: 8*tpt,inset: 3*tpt,header: ([试块厚/mm], [缺陷声时/微秒], [底面声时/微秒], [缺陷深度/mm], [反算厚度/mm], [厚度百分差/%]),
 rows: range(1,count("defect_echo_us")+1).map(i => (reading("defect_thickness_mm",i),reading("defect_echo_us",i),reading("bottom_echo_us",i),reading("defect_depth_mm",i),reading("bottom_thickness_mm",i),reading("bottom_error_percent",i))))
#section[讨论与分析]
重复性标准不确定度采用 $u_A=sqrt(sum (x_i-overline(x))^2/(n(n-1)))$。以上声速与延时统计只描述所填重复记录的离散性，未包括厚度、时基、阈值及耦合层误差；缺陷深度未自动给出完整不确定度，且标定声速与延时存在相关性。

请结合重复按压、探头倾斜、耦合层厚度和声时特征点选择分析随机误差与系统误差。两厚度法要求同种材料及相同系统延时；缺陷定位要求钢试块具有可采用该标定的声速。底面厚度反算偏差较大时应重新检查。单个回波幅度不能直接确定缺陷尺寸，尺寸估计还需扫描、参考试块与声束参数，不自动推断孔径。
#reflection()
#section[实验结论]
钢和有机玻璃的平均纵波速度分别为 #result("steel_speed_mean") m/s 和 #result("organic_speed_mean") m/s；相对于实填参考值 #result("steel_reference_ms") m/s、#result("organic_reference_ms") m/s 的百分差分别为 #result("steel_error_percent")% 和 #result("organic_error_percent")%。横穿孔深度见定位表，应结合底面反算和原始波形判断可信度。
#records()
