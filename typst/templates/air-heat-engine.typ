#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
认识斯特林空气热机循环和活塞/飞轮运动，测不同冷热条件下的循环功与卡诺间接比较量，测负载力矩、转速、输出功率及电输入到轴输出效率。
#section[实验原理]
工作活塞封闭气体并对外做功，位移活塞使气体在冷热区交换，二者相位不同。完整循环净功为$W=integral.cont p dif V$，即p–V图面积。XY交流耦合会去掉绝对零位，但完整闭合循环面积不受恒定p/V零偏影响；不能由交流图恢复绝对状态方程。

卡诺比$eta_C=1-T_C/T_H=Delta T/T_H$，温度须K。若热流导通系数等条件不变，热机每秒吸热近似正比ΔT，则nW/ΔT与ΔT/TH之间可作课程间接线性比较；nW/ΔT单位W/K，不能直接当热效率或据一条直线宣称严格证明卡诺定理。实际每循环吸热未测时，不能由循环面积独立算真正热效率。

转速输入rpm，n=rpm/60每秒；输出轴功率$P_o=2pi n M$，力矩必须Nm。本次原始单位 #f("torque_unit")（1Nm、2mN·m），后者乘0.001。实际电加热输入UI，η电轴=100Po/(UI)%；这包含热损失与传动损耗，不是以热端真实吸热为分母的热效率。各点输入功率应保持近似不变，原始U/I仍逐点保留。

XY循环实际面积输入V²，本次标定 #f("cycle_area_j_v2") J/V²（课程约0.288）。选测有一整圈同步X/Y点时，依采集顺序梯形计算闭合∮YdX并取绝对面积，保留方向符号与首末间距供核对；只在确认一整圈时有循环功意义，不将多圈或开放片段强制当本次循环。
#section[实验仪器与操作]
电加热空气热机、测试仪、电源、冷热温度探头、光电门、力矩计与示波器/计算机。按仪器要求接线，先加热并手拨飞轮启动，分档加热每次等温度/转速稳定约15min后读数；负载测量保持输入稳定、逐步调整摩擦力矩。高温玻璃、停止后余热及飞轮边缘按现场规范操作，未运行时不持续大功率加热。实际数据必须来自稳定读数，理论图不得代替采集图。
#section[数据记录与处理]
#subsection[空载不同冷热条件]
#report-table(header:([加热U/V],[热端/℃],[冷端/℃],[转速/rpm],[实际XY面积/V²]),rows:range(1,count("scan_hot_c")+1).map(i=>(reading("scan_heater_v",i),reading("scan_hot_c",i),reading("scan_cold_c",i),reading("scan_rpm",i),reading("scan_area_v2",i))))
#report-table(header:([热端/K],[ΔT/K],[ΔT/TH],[每秒转速],[循环功/J],[nW/ΔT /(W/K)]),rows:range(1,count("scan_hot_c")+1).map(i=>(reading("engine_scan_hot_k",i),reading("engine_scan_delta_k",i),reading("engine_scan_carnot_ratio",i),reading("engine_scan_speed_r_s",i),reading("engine_scan_work_j",i),reading("engine_scan_proxy_w_k",i))))
#plot(((points:points("engine_carnot_proxy_points"),label:[实际间接比较量],line:false),(points:points("engine_carnot_proxy_line"),label:[带截距拟合],marks:false,color:red)),x-label:[ΔT/TH（K比）],y-label:[nW/ΔT /(W/K)])
斜率 #result("engine_carnot_proxy_slope") W/K，截距 #result("engine_carnot_proxy_intercept") W/K，R²=#result("engine_carnot_proxy_r2")。热损失、导热条件、传感器位置和非稳态会影响此比较，未自动给实际热效率。
#subsection[稳定负载实际记录]
#report-table(header:([热端/℃],[冷端/℃],[rpm],[原始力矩],[加热U/V],[加热I/A]),rows:range(1,count("load_rpm")+1).map(i=>(reading("load_hot_c",i),reading("load_cold_c",i),reading("load_rpm",i),reading("load_torque_raw",i),reading("load_heater_v",i),reading("load_heater_a",i))))
#report-table(header:([Nm],[每秒转速],[输入/W],[轴输出/W],[电到轴η/%],[卡诺比/%]),rows:range(1,count("load_rpm")+1).map(i=>(reading("engine_load_torque_nm",i),reading("engine_load_speed_r_s",i),reading("engine_load_input_w",i),reading("engine_load_output_w",i),reading("engine_load_electric_efficiency_pct",i),reading("engine_load_carnot_pct",i))))
#plot(((points:points("engine_output_speed_points"),label:[实际负载点],line:false),),x-label:[转速/rpm],y-label:[轴输出/W])
#plot(((points:points("engine_efficiency_speed_points"),label:[电输入到轴效率],line:false),),x-label:[转速/rpm],y-label:[η/%])
#plot(((points:points("engine_output_torque_points"),label:[实际负载点],line:false),),x-label:[力矩/Nm],y-label:[轴输出/W])
实际输入范围 #result("engine_load_input_min_w") 至 #result("engine_load_input_max_w") W；最大已测轴功率 #result("engine_max_measured_w") W，对应 #result("engine_max_measured_rpm") rpm。未外插连续最优点。
#for i in range(1,count("load_rpm")+1){[第 #i 点诊断：#reading("engine_load_state",i)。#parbreak()]}
#subsection[选测完整XY循环]
#if count("pv_scan_index")==0 {[未输入逐点XY数据；循环面积来自上述本次实际估算/仪器记录，原图附后。]} else {
 report-table(header:([空载组行号],[同步X/V],[同步Y/V]),rows:range(1,count("pv_scan_index")+1).map(i=>(reading("pv_scan_index",i),reading("pv_x_v",i),reading("pv_y_v",i))))
 for i in range(1,int(report.fields.at("engine_pv_count"))+1){let id=(if i < 10 {"0"} else {""})+str(i);subsection([对应空载第 #reading("engine_pv_scan",i) 组]);plot(((points:points("engine_pv_"+id+"_points"),label:[实际顺序闭合XY]),),x-label:[体积信号X/V],y-label:[压强信号Y/V]);[有符号∮YdX=#reading("engine_pv_signed_v2",i) V²，首末间距 #reading("engine_pv_gap_v",i) V，绝对面积换循环功 #reading("engine_pv_work_j",i) J；与上表本次实际面积的带符号百分差 #reading("engine_pv_area_difference_pct",i)%。须确认完整单圈，不能仅据闭合绘图认为片段有效。]}
}
#section[分析与讨论]
解释活塞相位和p–V面积、热端/冷端读数位置及热平衡；比较不同负载下转速、力矩与功率，讨论电到轴效率与真正吸热效率的区别。检查rpm、Nm/mNm、XY电压档位与面积标定，分析直接热流未测造成的限制；未自动给完整不确定度。
#reflection()
#section[实验结论]
按实际循环与稳定负载数据报告间接比较、最大已测功率和电到轴效率，明确单位、标定和热输入未独立测量的限制。
#records()
