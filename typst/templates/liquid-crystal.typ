#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
认识TN液晶的各向异性与电光效应，测常白液晶光开关电光特性、10–90%光响应时间及水平/垂直视角对比度，理解16×16扫描矩阵显示原理。
#section[实验原理]
TN上下电极表面定向相互垂直，分子在盒中扭曲90°。合适条件下线偏振随分子转向，可通过正交检偏器；足够电场使分子趋向场方向，光波导旋转效应减弱而关断，形成常白模式。液晶调制外来光，不能把其透过率曲线当自身发光功率。

本课透过率以零电压正入射校准为100%，三次同电压读数取算术均值并保留均值重复性标准不确定度。阈值电压对应90%，关断电压对应10%，按实际平均曲线的唯一下降交叉作相邻点线性插值；未跨越时不外插，多交叉或平台时标未确定。未强制单调化或将最小值重新归零，超过100%的相对读数保留并须核对标定。

上升时间是光透过强度从10%升至90%的时差，下降是90%降至10%的时差，均相对同一光信号的实测低/高平台；常白模式中光强上升不必对应驱动电压上升。游标可为负时间，必须正确配对同一个光学边沿，不能把驱动周期或10–90%单边时刻直接当响应时长。

视角对比度$C=T_("open")/T_("closed")$；开通0V、关断2V。水平/垂直方向分别重新装板、标定，保留正负角及不对称性。若关断读数为零，则没有可量化分母，既不报无穷大也不替换成任意小数；没有噪声底标定时不能从零示值给出对比度下限。讲义 $C>5$ / $C<2$为观看效果经验说明，不是对所有液晶器件的通用验收标准。

16×16行列电极通过逐行扫描控制像素，实际亮暗取决于驱动和偏振模式。本次可选记录核对过的行/列和亮暗状态，未记录格不假装已测；最终字符及动态显示用本次真实照片/截图说明，不按输入自动宣称已在仪器上实现。
#section[实验仪器与操作]
液晶电光综合实验仪、光源、接收器、TN板、旋转台、16×16开关矩阵、数字示波器及Q9线。板凸起面朝光源，静态模式预热10–20分钟，检查正入射，0V按实际仪器条件校准100%；失准时重新测三次。0–6V扫描电光特性。时间响应在静态闪烁、正入射、直流耦合下同时观察驱动与光功率，实际驱动 #f("response_voltage_v") V。视角按−75至75°记录，旋转板90°更换方向须先断总电源。动态显示按讲义约80°与约5V设置，实际电压 #f("matrix_voltage_v") V；未做矩阵时0仅为未执行标记。
#section[数据记录与处理]
#subsection[三次电光特性]
#report-table(header:([U/V],[T1/%],[T2/%],[T3/%],[均值/%],[均值u/%]),rows:range(1,count("eo_voltage_v")+1).map(i=>(reading("eo_voltage_v",i),reading("eo_transmission_1",i),reading("eo_transmission_2",i),reading("eo_transmission_3",i),reading("lc_eo_mean_pct",i),reading("lc_eo_u_pct",i))))
#plot(((points:points("lc_eo_points"),label:[实测三次均值]),),x-label:[实际驱动电压/V],y-label:[相对透过率/%])
90%阈值：#result("lc_threshold_v_state")。#if report.fields.keys().contains("lc_threshold_v") {[对应U90=#result("lc_threshold_v") V。]}

10%关断：#result("lc_cutoff_v_state")。#if report.fields.keys().contains("lc_cutoff_v") {[对应U10=#result("lc_cutoff_v") V。]}
插值没有自动包含电压步长、曲线模型、标定漂移的完整不确定度。
#subsection[时间响应]
光功率信号实测低平台 #f("response_low_mv") mV、高平台 #f("response_high_mv") mV，10%/90%电平分别 #result("lc_response_level10_mv")/#result("lc_response_level90_mv") mV。须在附件保留驱动与光信号波形及游标。
#report-table(header:([上升t10/ms],[上升t90/ms],[上升时长/ms],[下降t90/ms],[下降t10/ms],[下降时长/ms]),rows:range(1,count("rise_t10_ms")+1).map(i=>(reading("rise_t10_ms",i),reading("rise_t90_ms",i),reading("lc_rise_ms",i),reading("fall_t90_ms",i),reading("fall_t10_ms",i),reading("lc_fall_ms",i))))
上升均值 #result("lc_rise_mean_ms") ms，均值重复性u=#result("lc_rise_u_ms") ms；下降均值 #result("lc_fall_mean_ms") ms，u=#result("lc_fall_u_ms") ms。单次测量u=0只表示没有可估重复性，不能解释为无误差。
#for (key,label) in (("horizontal","水平方向"),("vertical","垂直方向")) {
 subsection(text(label+"视角"))
 report-table(header:([角度/°],[0V开通T/%],[2V关断T/%],[对比度C]),rows:range(1,count(key+"_angle_deg")+1).map(i=>(reading(key+"_angle_deg",i),reading(key+"_open_pct",i),reading(key+"_closed_pct",i),reading("lc_"+key+"_contrast",i))))
 plot(((points:points("lc_"+key+"_open_points"),label:[0V开通]),(points:points("lc_"+key+"_closed_points"),label:[2V关断])),x-label:[带符号实际视角/°],y-label:[相对透过率/%])
 if report.plots.keys().contains("lc_"+key+"_contrast_points") {plot(((points:points("lc_"+key+"_contrast_points"),label:[可量化对比度],line:false),),x-label:[实际视角/°],y-label:[C])} else {[所有关断读数为零，未生成对比度曲线。]}
}
#subsection[矩阵显示实际记录]
#if count("matrix_row")==0 {[未输入逐像素核对记录；请以本次仪器字符/图像照片和操作说明记录实际完成情况。]} else {
 report-table(header:([行1–16],[列1–16],[观察1亮0暗]),rows:range(1,count("matrix_row")+1).map(i=>(reading("matrix_row",i),reading("matrix_column",i),reading("matrix_state",i))))
 [这里只列本次实际核对的像素，未填写单元未判定；图像、清屏和循环显示效果见真实附件。]
}
#section[分析与讨论]
比较阈值与关断的间隔和扫描步长影响，解释光强响应与驱动电压方向差异；分析左右/俯仰不对称、零示值对比度和温度、偏振、校准影响。说明行列扫描如何组合字符、清屏与动态循环，不据一幅静态照片推断刷新率。
#reflection()
#section[实验结论]
按本次实测给出电光阈值（可确定时）、光学上升/下降时间、两方向视角及实际矩阵显示情况，缺少的现场记录如实注明。
#records()
