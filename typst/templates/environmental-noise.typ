#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)= {
 let raw=report.fields.at(key,default:"")
 let parts=raw.split(regex("[eE]"))
 if parts.len()==2 { $#text(parts.at(0)) times 10^(#text(str(int(parts.at(1)))))$ } else {text(raw)}
}
#show: report-layout
#cover()
#section[实验目的]
学习 BSWA308 声级计及声校准器的使用，测量交通噪声并进行统计分析；研究噪声随距离的变化，完成昼间区域等大网格普查及实际测点分布图。
#section[实验原理]
声级为对数能量量，等间隔采样的等效 A 声级为 $L_("A,eq")=10 log_(10)((sum_(i=1)^N 10^(L_i/10))/N)$，不是声级的算术平均。将 300 个实测值降序排列，按讲义取第 30、150、270 个分别作为 $L_10,L_50,L_90$，不做分位数插值。

交通噪声指数 $"TNI"=L_90+4(L_10-L_90)-30$；样本标准差 $sigma=sqrt((sum(L_i-overline(L))^2)/(N-1))$，噪声污染级 $L_("NP")=L_("A,eq")+2.56 sigma$。若声级近似正态，才可使用 $L_("eq,近似")=L_50+(L_10-L_90)^2/60$，以及 $L_("NP,近似")=L_50+(L_10-L_90)+(L_10-L_90)^2/60$。近似式仅列作诊断，不据车流量自动认定正态分布。

按讲义，车流量不小于 300 辆/h 取 $Delta L=10 log_(10)(r_A/r)$，较低车流量取系数 15。r 为车道中心至测点距离，须先将道路边界距离加车道中心偏移。区域总体水平取等大网格测点 Leq 的算术平均；不得用这个平均评价独立厂界或施工边界测点。
#section[实验仪器]
BSWA308 声级计两台、声校准器、外接电源及距离测量工具。交通 A 测点使用 A 频率计权、慢（S）档，5 s 间隔；测量前后校准差必须严格小于 0.5 dB，超过时重新测量。不同频率/时间计权数据不得混填。
#section[实验内容]
选择两路口之间的代表性路段，避开非道路声源与反射物，按讲义布置 A 测点和不同距离的 B 测点。同步统计 25 min 车流量；B 点连续测量标准时长 20 min，课时简化至少 10 min。区域普查在昼间，同一声功能区划分等大正方形网格，取网格中心或最近可测位置；每点 10 min，课时简化至少 5 min。记录位置、天气、风速、工况、测量起止时刻与计权设置，按实际情况补充附件与讨论。
#section[数据记录与处理]
#subsection[校准与测量设置]
#report-table(header:([测量组],[测前/dB],[测后/dB],[绝对差/dB]),rows:(("traffic","交通噪声"),("grid","区域普查")).map(((key,title))=>(text(title),f("calibration_"+key+"_before_db"),f("calibration_"+key+"_after_db"),result(key+"_calibration_difference"))))
A 测点距道路边界 #f("traffic_edge_m") m，边界至所取车道中心 #f("lane_center_offset_m") m；25 min 共 #f("vehicle_count") 辆，折算 #result("traffic_flow_hour") 辆/h。B 点每点 #f("distance_duration_s") s。
#subsection[交通噪声原始读数]
以下按实际采集顺序列出 300 个 A 声级，单位 dB(A)。序号 i 对应从首个读数起 (i−1)×5 s；分析窗口按讲义取 300×5=1500 s。
#report-table(size:8*tpt,inset:3*tpt,header:([序号],[声级],[序号],[声级],[序号],[声级],[序号],[声级],[序号],[声级]),rows:range(1,61).map(row=>range(5).map(col=>{let i=row+60*col;(text(str(i)),reading("traffic_level_db",i))}).flatten()))
#plot(((points:points("traffic_points"),label:[瞬时 A 声级],marks:false),),x-label:[距首个读数时间/s],y-label:[A 声级/dB(A)])
#subsection[统计分析]
#report-table(header:([统计量],[数值/dB(A)]),rows:(([$L_("A,eq")$],result("traffic_leq")),([算术平均],result("traffic_arithmetic_mean")),([样本标准差 σ],result("traffic_sigma")),([$L_10$（降序第30个）],result("traffic_l10")),([$L_50$（降序第150个）],result("traffic_l50")),([$L_90$（降序第270个）],result("traffic_l90")),([采样最大值],result("traffic_max")),([采样最小值],result("traffic_min")),([TNI],result("traffic_tni")),([NPL（实测能量与样本标准差）],result("traffic_npl")),([正态假设下 Leq 近似],result("traffic_normal_leq")),([正态假设下 NPL 近似],result("traffic_normal_npl"))))
#plot(((points:points("traffic_histogram"),label:[10 组等宽区间频数],marks:false),),x-label:[区间中心声级/dB(A)],y-label:[读数个数])
#plot(((points:points("traffic_cumulative"),label:[降序累计比例],marks:false),),x-label:[A 声级/dB(A)],y-label:[累计读数比例/%])
频数图最后一组包含最大值；若全部读数相同，则采用 1 dB 分组宽度。累计曲线表示按排序秩得到的经验比例，等值读数存在并列，不声称严格大于某级的连续概率。采样最大、最小值也不等于设备整个时间历程的瞬时极值。
#subsection[距离衰减]
#report-table(size:8*tpt,inset:3*tpt,header:([道路边界距/m],[车道中心距/m],[实测Leq/dB],[相对A点模型/dB],[实测−模型/dB]),rows:range(1,count("distance_edge_m")+1).map(i=>(reading("distance_edge_m",i),reading("distance_center_m",i),reading("distance_leq_db",i),reading("distance_theory_db",i),reading("distance_residual_db",i))))
#plot(((points:points("distance_measured_points"),label:[实测 B 点]),(points:points("distance_theory_points"),label:[相对 A 点传播模型],color:red)),x-label:[车道中心至测点距离/m],y-label:[Leq/dB(A)])
本次采用 #result("distance_log_coefficient") 倍常用对数。A 与 B 应为具有代表性的相同交通工况；反射、遮挡、背景及不同测量窗口会改变衰减，不将此模型曲线认作实际观测。
#subsection[昼间区域等大网格普查]
本次比较限值 #f("grid_limit_db") dB(A)，由课程指定的声功能区和时段填写。以下结论只与该实填数值比较，未自动确定区域类别及现行法规适用性。
#report-table(size:8*tpt,inset:3*tpt,header:([编号],[x/m],[y/m],[Leq/dB(A)],[时长/s],[相对限值/dB],[比较]),rows:range(1,count("grid_x_m")+1).map(i=>(text(str(i)),reading("grid_x_m",i),reading("grid_y_m",i),reading("grid_leq_db",i),reading("grid_duration_s",i),reading("grid_difference_db",i),f(ix("grid_comparison",i)))))
等大网格测点算术平均 #result("grid_mean") dB(A)，不高于指定限值 #result("grid_pass_count") 点，占 #result("grid_pass_percent")%。仅在网格等面积且覆盖完整时，这个比例才能用作所测网格覆盖区域的面积比例；不能据稀疏抽样推断全城面积。
#let map-series=range(1,count("grid_x_m")+1).map(i=>(points:((float(report.fields.at(ix("grid_x_m",i))),float(report.fields.at(ix("grid_y_m",i)))),),label:[],line:false,color:if float(report.fields.at(ix("grid_difference_db",i)))>0 {red}else{blue}))
#plot(map-series,x-label:[本地横坐标/m],y-label:[本地纵坐标/m],annotations:range(1,count("grid_x_m")+1).map(i=>(point:map-series.at(i - 1).points.at(0),label:text(str(i)))),legend:"right")
红点高于实填限值，蓝点不高于限值；数字对应表内编号。图中只标实际坐标，无底图、空间插值或未测网格。坐标原点、方向、网格边界、实际移动位置及现场地图请在记录附件中注明。
#section[讨论与分析]
比较能量等效与正态近似，结合频数分布、时序与经验累计曲线分析是否适合正态假设；车流量达到讲义所述阈值只是经验条件。说明新能源汽车驱动噪声与轮胎噪声、相交/平行道路及地面高架复合道路的影响。现场天气、测点反射、校准、背景声、计权和窗口长度如何影响结果？哪些测量条件实际满足？本实验未将抽样离散性自动换算成完整合成不确定度。
#reflection()
#section[实验结论]
A 点 Leq=#result("traffic_leq") dB(A)，TNI=#result("traffic_tni")，NPL=#result("traffic_npl") dB(A)；昼间区域等大网格平均 #result("grid_mean") dB(A)。请按实际工况判断距离模型、统计分布及区域比较的适用性，补充测点与环境记录。
#records()
