#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
验证超声直射及反射多普勒效应并测声速，作为速度传感器研究自由落体、弹簧简谐振动及竖直牛顿第二定律；有实际数据时扩展水平直射/反射结构。
#section[实验原理]
速度正方向统一为朝声源。静止声源、运动接收器直射$f=f_0(1+v/c)$，所以$v=c(f/f_0-1)$，频率对光电门有符号速度拟合斜率k=f0/c。反射精确$f=f_0(c+v)/(c-v)$，$v=c(f-f_0)/(f+f_0)$；低速近似$v=(c/2)(f/f_0-1)$，对应频率斜率约2f0/c。不能将光本身的多普勒频移用于此装置的红外转发：红外链只转传接收到的超声频率。

声速温度参考严格采用本讲义原图$c_("参考")=331sqrt(1+t/273)$ m/s；未把其他实验采用的常数混入。本次实际调谐f0=#f("source_hz") Hz、室温 #f("temperature_c")℃。反射除低速线性比较，另将z=(f−f0)/(f+f0)对独立光电门速度拟合，精确式斜率1/c；拟合带截距作为零点诊断，不强制通过理论零点。

自由落体以实际频率换速度后，选用区间作v对t带截距拟合，斜率为朝声源方向g。本次换速度声速来源 #f("velocity_sound_mode")（1温度参考、2直射实测、3反射实测），采用c=#result("doppler_used_c") m/s；没有先用g倒推c再声称独立测g。未选用点仍保存并绘图，人工选区应说明剩磁、失准或碰撞证据，不能为得到期望g删点。

静态弹簧k=加挂质量×独立g参考/伸长增量；忽略弹簧有效质量时理论ω0=√(k/M)。同相位频率最大值的首末实际时差除累计完整周期差给T，ω=2π/T，不能把任意相邻最大/最小算同相位周期。未自动按频率噪声最高的点识别峰。

竖直滑轮$a=g[(1-C)M-m]/[(1-C)M+m+J/R^2]$；水平滑轮$a=g[(1-C)m+M sin theta]/[(1-C)m+M+J/R^2]$，θ沿运动方向下倾为正。C为本次采用摩擦系数、J/R²为等效质量。原图参数0.07和0.0264kg仅为课程采用值，实际大滑轮须确认；每布局至少四个不同m，各试次先按连续实际频率段拟合a，再以模型无量纲质量比为x、a为y带截距拟合，斜率比较独立g参考。不把中间显示修约值重新用于拟合。
#section[实验仪器与操作]
多普勒综合测试仪、声源、超声/红外转发和接收组件、光电门、导轨/电机、落锤、立架、大滑轮、托码、粗弹簧及防撞架。先充电并确认锁定，同轴对准，不遮信号；清洁导轨，检查皮带松紧和支架。自由落体对准声源并装缓冲保护，采样时刻/步距按本次设置，首末不可靠点需用证据说明。简谐先开始振动再采集；牛顿至少四组不同砝码质量，防落锤/砝码撞击，水平线绳按现场要求走龙门架下方。
#section[数据记录与处理]
#for (key,label) in (("direct","水平红外直射"),("reflection","水平反射")) {
 subsection(text(label+"声速"))
 report-table(header:([光电门有符号速度/m/s],[实际接收频率/Hz]),rows:range(1,count(key+"_velocity_m_s")+1).map(i=>(reading(key+"_velocity_m_s",i),reading(key+"_frequency_hz",i))))
 plot(((points:points("doppler_"+key+"_points"),label:[实测],line:false),(points:points("doppler_"+key+"_line"),label:[带截距线性比较],marks:false,color:red)),x-label:[朝声源为正v/(m/s)],y-label:[实际f/Hz])
 [频率斜率 #result("doppler_"+key+"_slope") Hz/(m/s)，截距 #result("doppler_"+key+"_intercept") Hz，R²=#result("doppler_"+key+"_r2")；按本次反射模型设置给声速 #result("doppler_"+key+"_c") m/s，温度参考 #result("doppler_theory_c") m/s，绝对百分差 #result("doppler_"+key+"_error_pct")%。]
}
反射精确变换拟合声速 #result("doppler_reflection_exact_c") m/s；反射模式 #f("reflection_model")（1课程低速近似、2精确变换）。低速直线拟合在非低速时有系统偏差，不能仅看R²就称精确规律。
#subsection[自由落体完整记录与选区]
#report-table(header:([实际t/s],[实际f/Hz],[选用0/1],[换算v/(m/s)]),rows:range(1,count("fall_time_s")+1).map(i=>(reading("fall_time_s",i),reading("fall_frequency_hz",i),reading("fall_use",i),reading("doppler_fall_velocity_m_s",i))))
#plot(((points:points("doppler_fall_all_points"),label:[全部实际点],line:false),(points:points("doppler_fall_line"),label:[选区带截距拟合],marks:false,color:red)),x-label:[实际采样t/s],y-label:[v/(m/s)])
g=#result("doppler_fall_slope") m/s²，条件统计u=#result("doppler_fall_slope_u") m/s²；独立参考 #f("reference_g") m/s²，绝对百分差 #result("doppler_fall_g_error_pct")%。没有自动包含声速、时间、频率和夹角系统误差。
#subsection[简谐振动]
加挂砝码 #f("spring_added_kg") kg，伸长增量 #f("spring_extension_m") m，落锤振动质量 #f("spring_oscillator_kg") kg。静态k=#result("doppler_spring_k") N/m，忽略弹簧有效质量的理论ω0=#result("doppler_spring_theory_omega") rad/s。
#report-table(header:([实际t/s],[实际f/Hz],[换算v/(m/s)]),rows:range(1,count("spring_time_s")+1).map(i=>(reading("spring_time_s",i),reading("spring_frequency_hz",i),reading("doppler_spring_velocity_m_s",i))))
#plot(((points:points("doppler_spring_velocity_points"),label:[完整实际振动]),),x-label:[实际t/s],y-label:[朝声源为正v/(m/s)])
#report-table(header:([同相位累计周期号],[实际峰时刻/s]),rows:range(1,count("spring_peak_cycle")+1).map(i=>(reading("spring_peak_cycle",i),reading("spring_peak_time_s",i))))
T=#result("doppler_spring_period_s") s，ω=#result("doppler_spring_omega") rad/s，与理论绝对百分差 #result("doppler_spring_error_pct")%。峰位置须在本次序列内，累计周期差不能与采样点数混淆。
#subsection[牛顿实验参数与完整频率]
竖直M=#f("vertical_M_kg") kg，C=#f("vertical_friction")；水平直射/反射M分别 #f("horizontal_direct_M_kg")/#f("horizontal_reflect_M_kg") kg，水平C=#f("horizontal_friction")，θ=#f("horizontal_angle_deg")°；J/R²=#f("pulley_equivalent_kg") kg。
#report-table(header:([布局],[试次],[砝码m/kg],[实际t/s],[实际f/Hz],[选用0/1]),rows:range(1,count("newton_trial")+1).map(i=>(reading("newton_layout",i),reading("newton_trial",i),reading("newton_mass_kg",i),reading("newton_time_s",i),reading("newton_frequency_hz",i),reading("newton_use",i))))
#let group-count=int(report.fields.at("doppler_newton_group_count"))
#for i in range(1,group-count+1) {
 let id=(if i < 10 {"0"} else {""})+str(i)
 subsection([布局 #reading("doppler_newton_layout",i) 试次 #reading("doppler_newton_trial",i)])
 plot(((points:points("doppler_newton_"+id+"_all_points"),label:[全部实际点],line:false),(points:points("doppler_newton_"+id+"_line"),label:[选区速度拟合],marks:false,color:red)),x-label:[实际t/s],y-label:[v/(m/s)])
 [m=#reading("doppler_newton_mass_kg",i) kg，模型质量比x=#reading("doppler_newton_ratio",i)，拟合a=#reading("doppler_newton_acceleration",i) m/s²，条件u=#reading("doppler_newton_acceleration_u",i) m/s²。]
}
#for (id,label) in (("01","竖直直射"),("02","选测水平直射"),("03","选测水平反射")) {
 let key="doppler_newton_layout_"+id
 subsection(text(label+"牛顿关系"))
 if report.plots.keys().contains(key+"_points") {
  plot(((points:points(key+"_points"),label:[各试次实际a],line:false),(points:points(key+"_line"),label:[a对质量比拟合],marks:false,color:red)),x-label:[含摩擦/等效质量的无量纲x],y-label:[a/(m/s²)])
  [斜率g=#result(key+"_slope") m/s²，条件u=#result(key+"_slope_u") m/s²，截距 #result(key+"_intercept") m/s²，R²=#result(key+"_r2")，独立g参考绝对百分差 #result(key+"_error_pct")%。]
 } else {[未提供本选测四组实际数据，不生成结果。]}
}
#section[分析与讨论]
比较直射/反射频移灵敏度与近似范围，说明红外转发作用；结合锁定、剩磁、端点失准和碰撞依据解释拟合区间。讨论简谐弹簧有效质量、静态标定和峰定位；牛顿模型中的摩擦、导轨倾斜、滑轮等效质量与共同声速误差会相关，条件拟合u不能替代完整误差预算。
#reflection()
#section[实验结论]
按本次四部分与已做选测给出声速、g、周期/角频率和牛顿关系，保留未选原始点及实际仪器设置。
#records()
