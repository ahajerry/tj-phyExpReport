#import "base.typ": *
#import "charts.typ": *
#let result(key)=text(report.fields.at(key,default:""))
#let reading(key,i)=result(ix(key,i))
#show: report-layout
#cover()
#section[实验目的与仪器]
掌握QJ23和自组惠斯登单臂电桥的平衡与灵敏度，使用DH6105开尔文双臂电桥、四端接线与电流换向测三种金属丝低电阻和电阻率，比较匹配与失配桥臂的影响。
#section[实验原理]
单臂Rx=(R1/R2)R0，三个独立桥臂标准不确定度按相对量平方和传播。失衡灵敏度S=Δn/(ΔR0/R0)。讲义给u2=(ΔR0/Δn)/10，实际以R0为读数时，传播至Rx还须乘倍率R1/R2；本报告并列给出原式数值与倍率修正项，合成u使用后者。这里保留课程1/10分格约定，不冒称完整溯源不确定度。

QJ23课程误差限（K=10）为倍率×a/100×(RN/10+R0)，RN是测量盘所用量程基准值。误差限不等同标准不确定度。色环标称值只用于百分差，不当精密标准。互易法交换R1与R2后重新调平，Rx=√(R0R0′)，两读数独立u的相对平方和乘Rx/2。

开尔文桥严格按本课桥臂命名：$R_x=(R_3/R_1) R_N+(r R_2)/(R_2+R_4+r)(R_3/R_1-R_4/R_2)$。匹配R3/R1=R4/R2时更正项为0，常用R1=R2、R3=R4。正反电流分别平衡读RN，取均值减弱接触/热电势；不把失配读数强行用简式。三种金属有效长度L为内侧电位接点间距，五次修正直径均值d，ρ=πd²Rx/(4L)。mm换算后输出Ω·m。
#section[操作与原始数据]
QJ23实际电源 #f("qj_supply_v") V，自组 #f("single_supply_v") V。先电源B后检流计G，断开先G后B；测量盘最大位尽量非零。低阻大电流会发热，应间歇测量，外侧电流端、内侧电位端，短粗线减小连接电阻。桥臂不少于100Ω。
#report-table(header:([标称/Ω],[倍率],[R0/Ω],[a/%],[RN/Ω],[Rx/Ω],[误差限/Ω],[百分差/%]),rows:range(1,count("qj_ratio")+1).map(i=>(reading("qj_nominal_ohm",i),reading("qj_ratio",i),reading("qj_dial_ohm",i),reading("qj_class_pct",i),reading("qj_reference_ohm",i),reading("dcb_qj_rx_ohm",i),reading("dcb_qj_limit_ohm",i),reading("dcb_qj_difference_pct",i))))
#report-table(header:([标称/Ω],[R1/Ω],[R2/Ω],[R0/Ω],[uR1/Ω],[uR2/Ω],[uR0/Ω]),rows:range(1,count("single_r0_ohm")+1).map(i=>(reading("single_nominal_ohm",i),reading("single_r1_ohm",i),reading("single_r2_ohm",i),reading("single_r0_ohm",i),reading("single_u1_ohm",i),reading("single_u2_ohm",i),reading("single_u0_ohm",i))))
#report-table(header:([ΔR0/Ω],[Δn/格],[Rx/Ω],[S/格],[桥臂u/Ω],[原式u2/Ω],[倍率u2/Ω],[合成u/Ω],[百分差/%]),rows:range(1,count("single_r0_ohm")+1).map(i=>(reading("single_delta_r0_ohm",i),reading("single_delta_n",i),reading("dcb_single_rx_ohm",i),reading("dcb_single_sensitivity",i),reading("dcb_single_arm_u",i),reading("dcb_single_course_u2",i),reading("dcb_single_u2",i),reading("dcb_single_u",i),reading("dcb_single_difference_pct",i))))
#if count("swap_r0_ohm")>0{report-table(header:([R0/Ω],[R0′/Ω],[uR0/Ω],[uR0′/Ω],[Rx/Ω],[条件u/Ω]),rows:range(1,count("swap_r0_ohm")+1).map(i=>(reading("swap_r0_ohm",i),reading("swap_r0_prime_ohm",i),reading("swap_u0_ohm",i),reading("swap_uprime_ohm",i),reading("dcb_swap_rx_ohm",i),reading("dcb_swap_u",i))))}
测微计零点 #f("diameter_zero_mm") mm，误差限 #f("diameter_limit_mm") mm。
#report-table(header:([样品],[直径原读数/mm]),rows:range(1,count("wire_material")+1).map(i=>(reading("wire_material",i),reading("wire_diameter_mm",i))))
#for id in range(1,4){par([样品#id：修正平均d=#result("dcb_diameter_"+str(id)) mm，含重复SEM和误差限/√3的u(d)=#result("dcb_diameter_u_"+str(id)) mm。])}
#report-table(header:([样品],[模式1匹配2失配],[L/mm],[R1/Ω],[R2/Ω],[R3/Ω],[R4/Ω],[r/Ω]),rows:range(1,count("kelvin_material")+1).map(i=>(reading("kelvin_material",i),reading("kelvin_mode",i),reading("kelvin_length_mm",i),reading("kelvin_r1_ohm",i),reading("kelvin_r2_ohm",i),reading("kelvin_r3_ohm",i),reading("kelvin_r4_ohm",i),reading("kelvin_link_ohm",i))))
#report-table(header:([样品],[正向RN/Ω],[反向RN/Ω],[简式Rx/Ω],[更正项/Ω],[更正Rx/Ω],[ρ/(Ω·m)]),rows:range(1,count("kelvin_material")+1).map(i=>(reading("kelvin_material",i),reading("kelvin_forward_ohm",i),reading("kelvin_reverse_ohm",i),reading("dcb_kelvin_base",i),reading("dcb_kelvin_correction",i),reading("dcb_kelvin_rx",i),reading("dcb_kelvin_rho",i))))
#for id in range(1,4){plot(((points:points("dcb_wire_"+str(id)+"_points"),label:[样品#id 匹配桥测量]),),x-label:[电位接点长度/mm],y-label:[电阻/Ω])}
#section[分析与结论]
比较同样品不同长度的ρ、正反换向、匹配和失配；记录实际材料名称与温度。未自动给ρ完整u，因桥臂、RN精度、连接线r、有效长度及相关性尚需评估。测径u不能单独冒充最终电阻率u。讨论四端法、互易法与提高电源电压的适用限度。
#reflection()
#records()
