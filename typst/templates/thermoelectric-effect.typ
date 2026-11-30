#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)={let v=report.fields.at(key,default:"");let a=v.split(regex("[eE]"));if a.len()==2 {$#text(a.at(0)) times 10^(#text(str(int(a.at(1)))))$} else {text(v)}}
#let materials=(("constantan","康铜"),("nichrome","镍铬"),("n","N型半导体"),("p","P型半导体"))
#show: report-layout
#cover()
#section[实验目的]
测量金属及半导体材料的相对塞贝克系数，比较其随温度的变化；定量核对热电偶四个基本定律；研究TEG温差发电组件的开路及负载特性，测量内阻并观察LED负载。
#section[实验原理]
在给定电极极性下，温差电势 $U=S(T_h-T_c)$，相对塞贝克系数 $S=U/Delta T$ 可正可负。它由两材料及温度决定，不能只凭未约定接线的电压正负给未知样品定型。不同平均温度下应比较对应的参考系数，不用一个常数替代整段参考曲线。

同种均质材料的总热电势近零，改变均质线长度不改变这一结论。中间导体两接入点温度相同的前提下，UAB与UAC应一致；参考电极定律为 $U_("AB")+U_("BC")=U_("AC")$，中间温度定律为 $E_20=E_21+E_10$。报告保留各原始电势及带符号残差，不把残差非零改写成验证成功。

TEG在相同温差下的输出关系为 $U_L=U_0-r I_L$，U对I的负斜率给内阻r。输入电功率 $P_h=U_h I_h$，输出电功率 $P_L=U_L I_L$。本征热电转换效率的分母为热端实际吸热功率QH，当前记录表测量的是加热器电输入Ph；因此本报告的PL/Ph仅表示系统电输入到电输出比，不声称测得PL/QH。
#section[实验仪器]
上下加热台、康铜/镍铬及N/P型半导体样品、四定律验证试件、信号放大器、采集器、两台直流电源、TEG组件、变送器、电阻箱和LED负载灯。TEG为两片串联、中央加热与两侧风冷；加热输入依讲义不超过30V。加热台保护温度105±5℃不是允许操作目标；应缓慢升温，避免接触热表面和风扇。
#section[实验内容]
按实际UAB极性校零并记录样品两端温度及微伏电势。基础测量在稳定温差下采集；温度变化测量使两端共同升温、温差尽量保持8–12K，在平均温度变化时比较系数。更换样品前按讲义充分降温。四定律分别记录对应电极电势；须确认中间导体接点等温、参考电极极性一致、中间温度分段一致，不能只凭数值残差判断这些条件已满足。

逐点测TEG加热电压、电流及开路电压；负载组加热器设定 #f("load_heater_voltage_v") V，改变电阻箱并在稳定后记录实际Ph、UL、IL、R。较大输出电流可因帕尔贴效应改变温差，U-I线性模型的适用性须核对残差和工况。LED接入前先将加热输入归零再缓慢增加，实际点亮电压和亮度变化在观察栏填写，不生成预设现象。
#section[数据记录与处理]
#subsection[四种材料的相对塞贝克系数]
参考系数由实际课程附录或样品资料填写，应记录来源、适用温度及电极极性；程序未内置缺失附录中的猜测值。误差按(S实测−S参考)/|S参考|×100%保留符号。
#for (key,title) in materials {
 subsection(text(title))
 let base="base_"+key
 report-table(size:8*tpt,inset:3*tpt,header:([高温/℃],[低温/℃],[ΔT/K],[U/μV],[S/(μV/K)],[参考/(μV/K)],[误差/%]),rows:range(1,count(base+"_hot_c")+1).map(i=>(reading(base+"_hot_c",i),reading(base+"_cold_c",i),reading(base+"_delta_k",i),reading(base+"_voltage_uv",i),reading(base+"_coefficient",i),reading(base+"_reference",i),reading(base+"_error_percent",i))))
 plot(((points:points("te_"+base+"_points"),label:[实测温差电势]),),x-label:[ΔT/K],y-label:[U/μV])
 if report.fields.at("te_"+base+"_fit_available",default:"")=="1" {[带截距诊断斜率 #result("te_"+base+"_slope") μV/K，截距 #result("te_"+base+"_intercept") μV；不同温度下的逐点U/ΔT与回归斜率不是同一个统计量。]}
}
#subsection[四个基本定律的原始记录与残差]
#for (key,title) in (("homogeneous","均质导体"),("conductor","中间导体"),("electrode","参考电极")) {
 subsection(text(title+"定律"))
 let base="law_"+key
 report-table(size:8*tpt,inset:3*tpt,header:([高温/℃],[低温/℃],[ΔT/K],[UAB/μV],[UAC/μV],[UBC/μV],[残差/μV]),rows:range(1,count(base+"_hot_c")+1).map(i=>(reading(base+"_hot_c",i),reading(base+"_cold_c",i),reading(base+"_delta_k",i),reading(base+"_ab_uv",i),reading(base+"_ac_uv",i),if key=="electrode" {reading(base+"_bc_uv",i)} else {[—]},reading(base+"_residual_uv",i))))
}
均质与中间导体表列残差为UAB−UAC；均质两电势本身是否近零也须单独检查，二者相等并不足以证明均质定律。参考电极残差为UAB+UBC−UAC。
#subsection[中间温度定律]
#report-table(size:8*tpt,inset:3*tpt,header:([T0/℃],[T1/℃],[T2/℃],[E10/μV],[E20/μV],[E21/μV],[E20−E21−E10/μV]),rows:range(1,count("law_temperature_t0_c")+1).map(i=>(reading("law_temperature_t0_c",i),reading("law_temperature_t1_c",i),reading("law_temperature_t2_c",i),reading("law_temperature_e10_uv",i),reading("law_temperature_e20_uv",i),reading("law_temperature_e21_uv",i),reading("law_temperature_residual_uv",i))))
#subsection[系数随平均温度的变化]
#for (key,title) in materials {
 subsection(text(title))
 let base="vary_"+key
 report-table(size:8*tpt,inset:3*tpt,header:([高温/℃],[低温/℃],[ΔT/K],[U/μV],[S/(μV/K)],[该温度参考],[误差/%]),rows:range(1,count(base+"_hot_c")+1).map(i=>(reading(base+"_hot_c",i),reading(base+"_cold_c",i),reading(base+"_delta_k",i),reading(base+"_voltage_uv",i),reading(base+"_coefficient",i),reading(base+"_reference",i),reading(base+"_error_percent",i))))
 plot(((points:points("te_"+base+"_temperature_points"),label:[逐点U/ΔT]),),x-label:[两端平均温度/℃],y-label:[S/(μV/K)])
}
请核对各行温差是否处于讲义8–12K目标窗口及实际温度稳定程度；本报告保留所有实测值，不把窗口外读数改成10K或自动宣称已稳定。
#subsection[TEG开路电压与加热功率]
#report-table(header:([Uh/V],[Ih/A],[Ph/W],[开路U/V]),rows:range(1,count("open_heater_v")+1).map(i=>(reading("open_heater_v",i),reading("open_heater_a",i),reading("open_input_w",i),reading("open_voltage_v",i))))
#plot(((points:points("te_open_points"),label:[实测],line:false),(points:points("te_open_line"),label:[带截距诊断],marks:false,color:red)),x-label:[加热电输入功率/W],y-label:[开路电压/V])
诊断斜率 #result("te_open_slope") V/W，截距 #result("te_open_intercept") V，R²=#result("te_open_r2")。
#subsection[TEG输出伏安特性与内阻]
#report-table(size:8*tpt,inset:3*tpt,header:([Ph/W],[UL/V],[IL/A],[负载R/Ω],[UL/IL/Ω],[差值/Ω],[PL/W],[PL/Ph/%]),rows:range(1,count("load_input_w")+1).map(i=>(reading("load_input_w",i),reading("load_voltage_v",i),reading("load_current_a",i),reading("load_resistance_ohm",i),reading("load_measured_r_ohm",i),reading("load_r_difference_ohm",i),reading("load_output_w",i),reading("load_electrical_ratio_percent",i))))
#plot(((points:points("te_load_points"),label:[实际负载],line:false),(points:points("te_load_line"),label:[线性模型],marks:false,color:red)),x-label:[输出电流/A],y-label:[输出电压/V])
输入功率范围 #result("te_load_input_min_w")–#result("te_load_input_max_w") W；内阻=(#result("te_internal_r_ohm") ± #result("te_internal_r_u_ohm")) Ω，外推开路电压 #result("te_load_intercept") V，R²=#result("te_load_r2")。UL/IL与电阻箱值的差异供接线、仪器及状态检查，不能用电阻箱设定值替代实测IL。
#section[讨论与分析]
系数及极性必须联系电极定义和平均温度。基础组逐点相除不自动提供完整不确定度；TEG内阻仅传播回归斜率残差，未计电压/电流、稳态温差漂移和接触热阻。残差不为零不自动判定定律失效，接点不等温或参考电极接反也可导致差异。说明提高材料性能和器件效率的条件、半导体热电偶的可行性以及热损失；未测QH时不能把PL/Ph作为材料本征效率。
#reflection()
#subsection[LED负载实际观察]
请填写实际接线、开始可辨点亮的加热设置、亮度变化和稳定程度，并附需要的原始照片；此处不预填观察到的现象。
#section[实验结论]
四种样品的相对塞贝克系数及四定律残差见实填表。TEG测得线性模型内阻 #result("te_internal_r_ohm") Ω；请据实际残差、工况和未计误差评价结论，补充参考系数来源。
#records()
