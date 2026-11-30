#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
研究电功与量热，使用PT1000测温与一元线性回归进行牛顿散热修正，比较修正前后热功当量并区分SI能量比和J/cal表示。
#section[实验原理]
实际总热容$C_m=c_("水") m_("水")+c_("筒") m_("筒")+C_("加热器")$，本课水4.18J/(g·K)、铜0.389J/(g·K)、加热器/搅拌器64.35J/K。电功W=平均U×平均I×实际记录时长，忽略损失时J比=W/(CmΔT)。由于Cm已用J/K，J比是无量纲、参考1；若以cal计算热量，同一结果对应J比×4.1868 J/cal。不能将SI热容直接代入后得到的数值1当作1J/cal。

牛顿冷却模型$dif T/dif t=P/(J_("比") C_m)-K(T-T_("环"))$。相邻等时间记录的平均温度减实际环境温度为x，ΔT/Δt（Δt用秒）为y，带截距回归y=a+bx，a=P/(J比Cm)、K=−b。求J比=P/(aCm)，正斜率不满足此冷却模型，不通过改符号制造散热修正。有限差分、区间平均及相邻点共享测温误差带来近似与相关，不将回归统计u当完整不确定度。

PT1000由实际恒流I(mA)和电压V求R=1000V/I Ω，$R/R_0=1+A t+B t^2$，课程A=0.0039083/K、B=−0.0000005775/K²，采用0–650℃；用数值稳定的二次根反解t。加热电压/电流的始末平均近似恒功率，若漂移明显应重新设计逐时功率积分/模型，本报告不自动假定任意变功率仍可用常量a。
#section[实验仪器与操作]
量热筒、纯水、加热器/搅拌器、测试电源、PT1000恒流及电压表、天平和计时。建议水约200–230g，先加热1–2min稳定后记录，连续30min通常31点/每分钟一次；本报告按本次实际等间隔读数处理，预热不并入首末记录区间。持续均匀搅拌，观察电源接触与读数，分别记录始末U/I；实际恒流和电压表接线按现场仪器。实验结束倒水擦干，避免长期浸泡腐蚀。
#section[数据记录与处理]
水净质量 #f("water_mass_g") g、铜筒 #f("cup_mass_g") g；采用水/铜比热 #f("water_c_j_g_k")/#f("cup_c_j_g_k") J/(g·K)，加热器热容 #f("heater_capacity_j_k") J/K；合计Cm=#result("joule_capacity_j_k") J/K，未计温度计热容。

实际环境 #f("ambient_c")℃，PT恒流 #f("pt_current_ma") mA，R0=#f("pt_r0_ohm") Ω。加热开始U/I=#f("heater_start_v") V/#f("heater_start_a") A，结束U/I=#f("heater_end_v") V/#f("heater_end_a") A；两端功率分别 #result("joule_start_power_w")/#result("joule_end_power_w") W，平均U×平均I采用P=#result("joule_power_w") W。原读数差异须用于讨论恒功率假设。
#report-table(header:([实际t/s],[实际PT电压/V],[R/Ω],[反解温度/℃]),rows:range(1,count("time_s")+1).map(i=>(reading("time_s",i),reading("pt_voltage_v",i),reading("joule_resistance_ohm",i),reading("joule_temperature_c",i))))
#plot(((points:points("joule_temperature_points"),label:[实际PT换算温度]),),x-label:[实际记录t/s],y-label:[温度/℃])
#report-table(header:([区间中时刻/s],[区间平均温度/℃],[x=均温−环境/K],[y=ΔT/Δt /(K/s)]),rows:range(1,count("time_s")).map(i=>(reading("joule_mid_time_s",i),reading("joule_mid_temperature_c",i),reading("joule_excess_k",i),reading("joule_rate_k_s",i))))
#plot(((points:points("joule_cooling_points"),label:[相邻差分实际点],line:false),(points:points("joule_cooling_line"),label:[y对x带截距回归],marks:false,color:red)),x-label:[区间平均温差/K],y-label:[升温率/(K/s)])
a=#result("joule_cooling_intercept") K/s，条件u(a)=#result("joule_cooling_intercept_u") K/s，b=#result("joule_cooling_slope") 每秒，K=#result("joule_cooling_per_s") 每秒，R²=#result("joule_cooling_r2")。
#report-table(header:([方法],[无量纲SI能量比],[SI参考1绝对差/%],[换算J/cal]),rows:(([未修正],result("joule_uncorrected_si"),result("joule_uncorrected_error_pct"),result("joule_uncorrected_j_cal")),([散热修正],result("joule_corrected_si"),result("joule_corrected_error_pct"),result("joule_corrected_j_cal"))))
修正SI比仅由截距残差传播的条件统计u=#result("joule_corrected_stat_u")，未自动包含功率、热容、温标、环境漂移和共享差分的相关性。
#section[分析与讨论]
比较修正前后能量比，解释为何SI参考为1、J/cal参考为4.1868；检查始末电功率、均匀搅拌和温差曲线。讨论相邻差分误差相关、有限采样间隔、PT分度及忽略温度计热容的影响，不把高R²当热模型全部成立的证明。
#reflection()
#section[实验结论]
按本次实际质量、温度和电气数据报告两种方法的结果及单位，说明散热修正适用假设和未评估项。
#records()
