#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#let trace(key,label,x,y)={
 report-table(size:8*tpt,header:(x,y),rows:range(1,count(key+"_time_ns")+1).map(i=>(reading(key+"_time_ns",i),reading(key+"_signal_mv",i))))
 plot(((points:points("nv_"+key+"_points"),label:label),),x-label:x,y-label:y)
}
#show: report-layout
#cover()
#section[实验目的]
通过金刚石NV色心的光学初始化、荧光读出和微波相干操控理解量子比特；测双共振、两源拉比振荡与自旋回波，观察D–J算法对应的回波方向；选做退相干时间和拉比频率随功率关系。
#section[实验原理]
NV色心基态自旋三重态在无外场时0与±1间能隙约2.87GHz，激光初始化与自旋相关荧光实现读出。外场解除±1简并，连续波扫频出现两个低谷；低频对应0与−1，高频对应0与+1。本报告只给实测频差，不在未给磁场方向、旋磁比和校准时自动反演磁场。

共振微波驱动下，初态0的布居发生拉比振荡，Ω=2π/T，π/2、π、2π推荐宽度为T/4、T/2、T。用同相极值时间t对实际整数周期编号n带截距拟合，斜率T；允许跨过周期但编号必须反映实际跨越数。不能把相邻峰谷的半周期当完整T。脉冲起点、初态、相位和仪器延迟影响首次翻转位置，周期导出的推荐值须结合原始波形校准，实际回波使用宽度单独记录。

π/2–自由演化–π–自由演化–π/2序列使静态失谐相位再聚焦。回波峰按本次实测曲线相对基线的最大绝对偏离点诊断，报告其符号和离散时间；不在采样点间插造精确峰位，也不把这一时间直接称为T2。

D–J实验依据讲义回波方向判别：常函数为正向，平衡函数为反向。用户指定共同回波窗及各曲线实际基线，只在窗内取最大绝对偏离，幅度不超过实测噪声阈值时标未分辨。仪器读出极性必须按现场参考确认，不能从DJ序号推定函数类型。

选做T2时使用完整自由演化总时间t，拟合$I=A exp(-(t/T_2)^2)+B$，A和B同时估计；在log(T2)网格搜索后局部细化，固定每个T2时线性求A/B，未对信号先取对数或把基线强置0。非线性路径使用float64，只给参数与残差诊断，没有给统计置信区间。功率P(W)=$10^((p_("dBm")-30)/10)$，考察同一源、同一共振下频率与√P关系，非线性、失谐及微波链路变化应结合残差分析。
#section[实验仪器与操作]
金刚石量子计算教学机、NV样品、激光及荧光探测、两路微波、脉冲序列编辑与采集软件。讲义激光520nm、零声子线637nm；实际设置及通道接线随原始附件记录。微波仅在−30至−10dBm内使用，扫描2500–3000MHz范围，实验结束及时关闭背部电源。

先做任意序列实验并保存序列；通道1为激光、3为采集、5为微波，脉冲长度/步进按设备限制设置。连续波确定两个共振，再分别校准MW1、MW2拉比与回波，最后执行DJ1–DJ4。循环、累加和功率均填实际值，未记录的脉冲序列、微波相位及精确时序不能由本报告自动补齐。
#section[数据记录与处理]
#subsection[连续波双共振]
实际功率 #f("cw_power_dbm") dBm，循环 #f("cw_cycles") 次。
#report-table(size:8*tpt,header:([频率/MHz],[荧光探测输出/mV]),rows:range(1,count("cw_frequency_mhz")+1).map(i=>(reading("cw_frequency_mhz",i),reading("cw_signal_mv",i))))
#plot(((points:points("nv_cw_points"),label:[实际扫频]),),x-label:[微波频率/MHz],y-label:[荧光探测输出/mV])
从局部谷值读出的低频共振 #f("cw_minus_mhz") MHz（0与−1）、高频共振 #f("cw_plus_mhz") MHz（0与+1）；频差 #result("nv_splitting_mhz") MHz，均值 #result("nv_center_mhz") MHz。软件仅检查实际扫频范围与顺序，不代替人工确认局部谷形。
#for (key,label) in (("mw1","MW1"),("mw2","MW2")) {
 subsection([#text(label) 拉比振荡])
 [拉比实际功率 #f(key+"_rabi_power_dbm") dBm，累加 #f(key+"_rabi_cycles") 次；采用对应CW共振，实际微波设置和起始相位见附件。]
 trace(key+"_rabi",[拉比实测],[微波持续时间/ns],[探测输出/mV])
 report-table(header:([同相极值周期编号],[实际时刻/ns]),rows:range(1,count(key+"_peak_order")+1).map(i=>(reading(key+"_peak_order",i),reading(key+"_peak_time_ns",i))))
 plot(((points:points("nv_"+key+"_period_points"),label:[标记极值],line:false),(points:points("nv_"+key+"_period_line"),label:[带截距周期回归],color:red,marks:false)),x-label:[实际整数周期编号],y-label:[极值时刻/ns])
 [完整周期 #result("nv_"+key+"_period_slope") ns，截距 #result("nv_"+key+"_period_intercept") ns，R²=#result("nv_"+key+"_period_r2")，回归分量u(T)=#result("nv_"+key+"_period_slope_u") ns；拉比频率 #result("nv_"+key+"_frequency_mhz") MHz。]
 report-table(header:([旋转角],[推荐宽度/ns],[理想初态0的结果]),rows:(([π/2],result("nv_"+key+"_half_ns"),[等权叠加，具体相位依赖脉冲相位]),([π],result("nv_"+key+"_pi_ns"),[翻转至1]),([2π],result("nv_"+key+"_two_pi_ns"),[回到0，允许全局相位])))
 subsection([#text(label) 自旋回波])
 [实际功率 #f(key+"_echo_power_dbm") dBm，累加 #f(key+"_echo_cycles") 次；实际π/2宽度 #f(key+"_echo_half_ns") ns、π宽度 #f(key+"_echo_pi_ns") ns，基线 #f(key+"_echo_baseline_mv") mV。实际输入轴是否为单臂或总演化时间按仪器导出记录，不自动乘2。]
 trace(key+"_echo",[实测回波],[原始演化时间轴/ns],[探测输出/mV])
 [最大离散绝对偏离点在 #result("nv_"+key+"_echo_peak_ns") ns，相对基线幅度 #result("nv_"+key+"_echo_amplitude_mv") mV。该点可能受噪声/窗口影响，请结合原始曲线确认；不据此给T2。]
}
#subsection[D–J算法]
MW1实际功率 #f("dj_mw1_power_dbm") dBm、MW2 #f("dj_mw2_power_dbm") dBm，累加 #f("dj_cycles") 次。判别窗 #f("dj_window_start_ns")–#f("dj_window_end_ns") ns，噪声阈值 #f("dj_threshold_mv") mV。回波时间、两源实际π/2/π/2π宽度、相位与四种控制门序列请在原始附件记录；本软件不推定其与拉比建议宽度完全一致。
#for i in (1,2,3,4) {
 let key="dj"+str(i)
 subsection([DJ#text(str(i))])
 trace(key,[实测回波],[实际输出时间/ns],[探测输出/mV])
 [实际基线 #f(key+"_baseline_mv") mV；窗内峰时刻 #result("nv_"+key+"_peak_ns") ns，带符号偏离 #result("nv_"+key+"_amplitude_mv") mV；本次诊断：#result("nv_"+key+"_classification")。]
}
#subsection[拉比频率与功率拓展]
#if count("power_dbm")==0 {[未输入实际拓展测量，不预填平方根关系成立。]} else {
 report-table(header:([功率/dBm],[绝对功率/W],[实际周期/ns],[频率/MHz]),rows:range(1,count("power_dbm")+1).map(i=>(reading("power_dbm",i),reading("nv_power_w",i),reading("power_period_ns",i),reading("nv_power_rabi_mhz",i))))
 plot(((points:points("nv_power_points"),label:[实测换算],line:false),(points:points("nv_power_line"),label:[带截距诊断],marks:false,color:red)),x-label:[√(P/μW)],y-label:[拉比频率/MHz])
 [斜率 #result("nv_power_slope") MHz/√μW，截距 #result("nv_power_intercept") MHz，R²=#result("nv_power_r2")。不强制过原点；确认同源同共振及链路后才讨论功率关系。]
}
#subsection[T2退相干拓展]
#if count("t2_total_time_ns")==0 {[未输入总演化时间与包络数据，不给T2。]} else {
 report-table(header:([完整总演化时间/ns],[实际包络/mV]),rows:range(1,count("t2_total_time_ns")+1).map(i=>(reading("t2_total_time_ns",i),reading("t2_signal_mv",i))))
 plot(((points:points("nv_t2_points"),label:[实际包络],line:false),(points:points("nv_t2_curve"),label:[A exp[−(t/T2)²]+B拟合],marks:false,color:red)),x-label:[完整总自由演化时间/ns],y-label:[实际包络/mV])
 [T2=#result("nv_t2_ns") ns，A=#result("nv_t2_amplitude_mv") mV，B=#result("nv_t2_background_mv") mV，R²=#result("nv_t2_r2")。无置信区间或完整不确定度；短范围、非高斯退相干或多种包络可使参数难以辨识，应结合扫描范围和残差审视。]
}
#section[讨论与分析]
说明自旋态荧光读出、循环累加和光子统计；讨论微波失谐对拉比频率、脉冲校准和幅度衰减的影响。区分退相干包络和回波中心，说明D–J读出对参考极性、时间窗、基线及噪声阈值的依赖。原始曲线和脉冲序列是判断门操作的依据，不能仅凭自动方向诊断声称门保真度或量子加速实验已验证。
#reflection()
#section[实验结论]
按实际双共振、两源周期、回波和四种DJ输出填写结论；未做T2/功率拓展时不写作已完成。请随原始附件保存设置、脉冲序列及局部谷/同相极值的选点依据。
#records()