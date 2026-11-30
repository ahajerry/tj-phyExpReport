#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
研究同轴磁耦合谐振无线电能传输，测频率、距离、已做选测负载变化对负载功率与网络效率的影响，识别实际频率分裂并估计耦合系数，区分谐振工作与最大功率跟踪。
#section[实验原理]
两LC回路通过互感交换能量，损耗、负载及耦合强弱共同决定输出；近距离强耦合时功率可能出现双峰，最大输出不一定在孤立谐振频率。临界耦合与谐振最大功率点重合需要对称Q等条件，不能把任意功率最大处都称固有共振。

本课使用有效值：Uv单位V，采样电阻电压Ui单位mV，负载UL及源监测Umon单位V，实际采样电阻Rs=#f("sense_resistance_ohm") Ω。输入有功$P_("in")=U_v U_i cos abs(phi)/R_s$ mW；实际纯阻负载功率$P_("actual")=1000 U_L^2/R_L$ mW，网络传输效率$eta=100 P_("actual")/P_("in")$ %。不以UvI的视在功率替代有功，也不称整个电源或充电链的总效率。相位绝对值单位rad而非度；非正输入有功时不提供有效效率，超过100%保留并标复核，不截断。

为比较相同信源幅度，按讲义将功率折算到5Vrms：$P_5=P_("actual")(5/U_("mon"))^2$。它依赖系统线性与同一工况，不是本次实际功耗；效率仍由同次实际电气读数计算。主图/跟踪比较采用P5，原始实测P另表保留。固定距离扫描的单峰中心或分裂谷需人工辨识，平均为f0；各距离f0功率取真实点或相邻已测功率线性插值，超范围不外插。最大功率只取已测离散点，不自动寻找连续峰或推断真实临界距离。

讲义式(13)以实际双峰差$Delta f=abs(f_2-f_1)$给$k=sqrt((Delta f/f_0)^2+1/(2Q_1^2)+1/(2Q_2^2))$，高Q才近似k≈Δf/f0。采用Q1=#f("q1")、Q2=#f("q2")，须说明测量/估计来源；课程串50Ω后Q约10.2，不应忽略修正项。公式适用于临界至强耦合、近谐振模型；未分裂时不硬套。实际两峰由曲线辨识，不将两个相邻最高采样点当不同峰。
#section[实验仪器与操作]
ZKY磁耦合无线电能传输仪、高频源、发射/接收适配器、同轴线圈轨道、匹配电阻、两台或分次同接线示波器。初始约8cm、2.2–3.8MHz、5Vrms，按实际仪器设置逐频/逐距采集，极值附近加密；实际可调整频距范围。基础负载本次 #f("matched_load_ohm") Ω，保持线圈同轴和接线。相位优先用同频波形比较，记录有效值和源监测，避免高频XY放大器相移误差。选测变阻按20–300Ω、共振频率，阻箱寄生参数需讨论；LED非线性负载演示另附实际接线/波形，不套用纯电阻UL²/R。
#section[数据记录与处理]
#subsection[实际基础扫描]
#report-table(header:([d/cm],[f/MHz],[Uv/V],[Ui/mV],[相位/rad],[UL/V],[Umon/V]),rows:range(1,count("scan_distance_cm")+1).map(i=>(reading("scan_distance_cm",i),reading("scan_frequency_mhz",i),reading("scan_input_v",i),reading("scan_sense_mv",i),reading("scan_phase_rad",i),reading("scan_load_v",i),reading("scan_monitor_v",i))))
#report-table(header:([序号],[输入有功/mW],[实际负载/mW],[折算P5/mW],[网络效率/%]),rows:range(1,count("scan_distance_cm")+1).map(i=>(text(str(i)),reading("wpt_scan_input_mw",i),reading("wpt_scan_actual_mw",i),reading("wpt_scan_normalized_mw",i),reading("wpt_scan_efficiency_pct",i))))
#for i in range(1,count("scan_distance_cm")+1) {if report.fields.at(ix("wpt_scan_state",i))!="按实际电气有功计算" {[第 #i 点：#reading("wpt_scan_state",i)。#parbreak()]}}
#subsection[人工谐振特征与平均]
#report-table(header:([来源距离/cm],[人工特征频率/MHz]),rows:range(1,count("marker_distance_cm")+1).map(i=>(reading("marker_distance_cm",i),reading("marker_frequency_mhz",i))))
平均f0=#result("wpt_resonance_mhz") MHz，原谱中请标明特征是单峰还是分裂谷。
#let group-count=int(report.fields.at("wpt_group_count"))
#for i in range(1,group-count+1) {
 let id=(if i < 10 { "0" } else { "" })+str(i)
 subsection([距离 #reading("wpt_group_distance_cm",i) cm])
 plot(((points:points("wpt_freq_"+id+"_points"),label:[折算5Vrms负载功率]),),x-label:[频率/MHz],y-label:[P5/mW])
 if report.plots.keys().contains("wpt_eta_"+id+"_points") {plot(((points:points("wpt_eta_"+id+"_points"),label:[有效输入工况效率],line:false),),x-label:[频率/MHz],y-label:[η/%])}
 [本组最大已测P5=#reading("wpt_group_max_mw",i) mW，发生在 #reading("wpt_group_max_frequency_mhz",i) MHz；同高多点时只列首个，不能据此推断峰数。f0处P5=#reading("wpt_group_resonance_mw",i) mW，η=#reading("wpt_group_resonance_efficiency_pct",i)%，来源：#reading("wpt_group_resonance_state",i)。]
}
#subsection[谐振与最大已测功率随距离比较]
#let distance-series=((points:points("wpt_max_distance_points"),label:[最大已测P5]),)
#if report.plots.keys().contains("wpt_resonance_distance_points") {distance-series.push((points:points("wpt_resonance_distance_points"),label:[f0处P5],color:red))}
#plot(distance-series,x-label:[实际距离/cm],y-label:[折算P5/mW])
可比较的f0记录中最大已测功率距离 #result("wpt_best_measured_distance_cm") cm，只是本次点集结果，真实临界距离须加密复核。
#if report.plots.keys().contains("wpt_resonance_eta_points") {plot(((points:points("wpt_resonance_eta_points"),label:[f0处效率],line:false),),x-label:[距离/cm],y-label:[η/%])}
#subsection[实际分裂双峰与耦合系数]
#if count("split_distance_cm")==0 {[未提供明确分裂双峰，不自动计算弱耦合区k。]} else {
 report-table(header:([d/cm],[低峰/MHz],[高峰/MHz],[Δf/MHz],[含Q修正k],[高Q近似]),rows:range(1,count("split_distance_cm")+1).map(i=>(reading("split_distance_cm",i),reading("split_low_mhz",i),reading("split_high_mhz",i),reading("wpt_split_delta_mhz",i),reading("wpt_split_k",i),reading("wpt_split_highq_k",i))))
 plot(((points:points("wpt_split_distance_points"),label:[含Q修正],line:false),),x-label:[实际距离/cm],y-label:[k])
}
#subsection[选测变阻负载]
#if count("load_distance_cm")==0 {[本选测未执行。]} else {
 [本选测各点实际频率应保持本次f0=#result("wpt_resonance_mhz") MHz，实际频率/接线请在原始截图核对。]
 report-table(header:([d/cm],[f/MHz],[RL/Ω],[Uv/V],[Ui/mV],[相位/rad],[UL/V],[Umon/V]),rows:range(1,count("load_distance_cm")+1).map(i=>(reading("load_distance_cm",i),reading("load_frequency_mhz",i),reading("load_resistance_ohm",i),reading("load_input_v",i),reading("load_sense_mv",i),reading("load_phase_rad",i),reading("load_load_v",i),reading("load_monitor_v",i))))
 report-table(header:([序号],[输入有功/mW],[实际负载/mW],[折算P5/mW],[效率/%]),rows:range(1,count("load_distance_cm")+1).map(i=>(text(str(i)),reading("wpt_load_input_mw",i),reading("wpt_load_actual_mw",i),reading("wpt_load_normalized_mw",i),reading("wpt_load_efficiency_pct",i))))
 for i in range(1,int(report.fields.at("wpt_load_group_count"))+1){let id=(if i < 10 { "0" } else { "" })+str(i);subsection([距离 #reading("wpt_load_group_distance_cm",i) cm]);plot(((points:points("wpt_load_"+id+"_points"),label:[负载扫描]),),x-label:[RL/Ω],y-label:[P5/mW]);if report.plots.keys().contains("wpt_load_eta_"+id+"_points"){plot(((points:points("wpt_load_eta_"+id+"_points"),label:[网络效率],line:false),),x-label:[RL/Ω],y-label:[η/%])}}
}
#section[分析与讨论]
比较最大已测功率与f0曲线，结合真实双峰讨论耦合区、Q修正与等效电路限制；分析高频相位、有效值、阻箱寄生、线圈对准及源幅度漂移。区分网络电气效率、归一化功率和LED演示的亮度，不能用演示照片直接求能量效率。
#reflection()
#section[实验结论]
给出本次频距扫描、共振特征、最大已测功率、已确认分裂与负载选测结果，并保留未确定效率及适用假设。
#records()
