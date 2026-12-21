#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)={
 let value=report.fields.at(ix(key,i),default:"")
 if value=="" {box(width:1em,height:1em)} else {text(value.clusters().join("\u{200b}"))}
}
#let result(key)=f(key)
// Empty source snapshots show placeholders without fabricating measurements.
#let doppler-points(key)=report.plots.at(key,default:()).map(p=>(float(p.at(0)),float(p.at(1))))
#let doppler-plot(series,..options)={
 if series.any(s=>s.points.len()>0) {
  plot(series,..options)
 } else {
  block(width:100%,breakable:false,inset:12pt,stroke:0.4pt+luma(190),above:10*tpt,below:10*tpt)[
   #align(center)[待填写实测数据后绘图]
   横轴：#options.named().at("x-label",default:[])；纵轴：#options.named().at("y-label",default:[])。
  ]
 }
}
#show: report-layout
#cover()
#section[实验目的]
研究直射与反射接收频率随速度的变化，验证超声多普勒效应并测量声速；将超声装置作为运动传感器，研究自由落体、弹簧简谐振动和滑轮系统，掌握由频率提取速度、加速度与周期的方法。比较独立光电门标定与温度参考，分析共同标定误差对后续运动测量的影响。
#section[实验原理]
#subsection[多普勒频移与声速标定]
相对运动改变单位时间内接收到的波面数。设静止声源频率为 $f_0$、声速为 $c$，朝声源为速度正方向。运动接收器的直射关系为
$ f=f_0(1+v/c), quad v=c(f/f_0-1). $
将独立光电门的有符号速度与同时接收的频率作带截距拟合 $f=k v+b$，由斜率得 $c=f_0/k$，截距用于诊断频率基线。

反射板先作为运动接收器接收声波，再作为运动声源反射声波，频移经历两次转换：
$ f=f_0(c+v)/(c-v), quad v=c(f-f_0)/(f+f_0). $
在 $abs(v/c)$ 很小时，$f approx f_0(1+2v/c)$，故 $c approx 2f_0/k$，反射频移灵敏度约为直射的两倍。另以 $z=(f-f_0)/(f+f_0)$ 对独立光电门速度作带截距拟合，由斜率 $1/c$ 求精确变换结果。低速近似与精确变换应分别比较，不能仅凭线性拟合的相关程度判断近似适用性。

红外组件将接收到的超声频率信息无线转发并解调，使运动组件摆脱导线牵引；测速频移来自超声传播过程。温度声速参考采用课程关系
$ c_("参考")=331 sqrt(1+t/273) quad "m/s", $
其中 $t$ 为摄氏温度。本次调谐频率 $f_0$ 为 #f("source_hz") Hz，室温 #f("temperature_c")℃。

#subsection[自由落体与共同速度标定]
自由落体满足 $v=v_0+g t$，速度—时间带截距拟合的斜率为朝声源方向的重力加速度。按所选声路模型将实际频率换算为速度；使用直射标定时，$v=(f-f_0)/k$。本次换速度声速来源 #f("velocity_sound_mode")（1温度参考、2直射实测、3反射实测），采用声速 $c$ 为 #result("doppler_used_c") m/s。

声速必须来自独立温度参考或光电门标定，不能先用已知重力加速度倒推声速再声称独立测量重力加速度。固定频率基线平移影响速度截距，频率随时间的变化率决定加速度。直射标定斜率的相对误差会按相反方向传递到速度和加速度；回归斜率标准误差只描述所选数据的条件统计离散。

#subsection[弹簧简谐振动]
弹簧加挂质量 $m$ 后伸长 $Delta x$，由静态平衡得
$ k=(m g_0)/(Delta x), quad M x''=-k x, quad omega_0=sqrt(k/M). $
这里 $g_0$ 为独立重力加速度参考，$M$ 为实际振动组件质量，$x$ 从平衡位置量起；理论角频率忽略弹簧有效质量。频率极大值对应朝声源方向的速度极大值。由同相位频率最大值的实际时刻与累计周期号求
$ T=(t_2-t_1)/(N_2-N_1), quad omega=(2pi)/T. $
采用首末同相峰之间的完整周期数，不将相邻最大值与最小值算作一个周期，也不将采样点数当作累计周期数。

#subsection[滑轮系统与牛顿第二定律]
竖直结构中，落锤质量为 $M$，托码与砝码总质量为 $m$，课程摩擦参数为 $C$，滑轮转动等效质量为 $J/R^2$。合并两侧平动与滑轮转动，模型为
$ a=g x, quad x=((1-C)M-m)/((1-C)M+m+J/R^2). $
选测水平结构采用
$ x=((1-C)m+M sin(theta))/((1-C)m+M+J/R^2), $
其中 $theta$ 沿运动方向下倾为正。质量差提供驱动力，滑轮转动增加系统惯性。每个布局至少测四个不同载荷，各试次先对连续实际频率段换算的速度作 $v=a t+b$ 拟合，再对 $a$ 与无量纲质量比 $x$ 作带截距拟合，斜率与独立 $g_0$ 比较。摩擦参数与等效质量按实际装置确认，计算不回读中间显示修约值。

#section[实验仪器与操作]
主要仪器包括多普勒综合测试仪、超声发射与接收组件、红外转发与接收组件、光电门、电动小车、导轨与传送带、竖直支架、电磁吸持组件、落锤、弹簧、滑轮、托码、砝码、天平和长度量具。记录实际仪器型号、分辨率与采样设置。
#subsection[水平直射与反射]
直射结构将超声发射器固定在导轨一端，小车承载超声接收与红外转发组件，固定红外接收器设在相应位置，光电门提供独立测速。各组件同轴对准，检查导轨清洁、传送带松紧和支架稳定。按仪器要求为转发组件充电，测量前解除充电线牵引。

开机后记录实际调谐频率，确认信号锁定，选定多个速度档位，记录小车通过光电门时的有符号速度及对应接收频率。反射结构将超声发射器与接收器固定在同一端，小车承载白屏反射板；探头正对白屏中心并等高，沿用独立测速流程。速度方向和频率单位须保持一致。
#subsection[自由落体]
将红外接收器、吸持组件、落锤与底部声源沿运动轴线对准，可用悬线校准落点，并设置缓冲保护。落锤充电后按仪器要求脱离充电触点，保持吸附；信号锁定后设置实际采样点数与步距，再释放落锤。按本次设置记录全部时刻与频率，明确计时零点。拟合选用列只控制连续拟合区间，未选点仍保存并绘图；对剩磁、端点失准或碰撞的判断须有实际依据。
#subsection[弹簧振动]
悬挂弹簧与落锤，称量实际振动组件和加挂砝码，测量加挂前后的伸长增量。使落锤围绕平衡位置作适当幅度的竖直振动，待振动开始后采样，记录实际点数、步距和完整频率序列。根据序列确定同一相位的频率最大值，记录实际峰时刻与累计周期编号，以多周期时长求平均周期；不自动将噪声最高点识别为峰。
#subsection[滑轮系统]
将落锤与托码分别挂在跨过滑轮的细绳两端，调整滑轮支杆，避免遮挡红外信号，并将落锤运动轴线与声源对准。称量实际组件及托码、砝码总质量，确认摩擦参数与滑轮等效质量。对至少四种不同载荷分别记录完整时刻、频率与选用标记，结合实际运动阶段选取连续拟合段，避免落底或碰撞影响。

水平直射与反射为选测，分别记录小车及接收组件或反射板的总质量、导轨倾角与声路设置；按现场要求布置线绳和支架。各布局均应保护落锤和砝码，防止撞击声源或滑轮。保留完整原始记录，不为得到预期结果删点。
#section[数据记录与处理]
#subsection[实验一：水平多普勒效应与声速测量]
#for (key,label) in (("direct","水平红外直射"),("reflection","水平反射")) {
 subsection(text(label+"声速"))
 report-table(header:([光电门有符号速度/m/s],[实际接收频率/Hz]),rows:range(1,count(key+"_velocity_m_s")+1).map(i=>(reading(key+"_velocity_m_s",i),reading(key+"_frequency_hz",i))))
 doppler-plot(((points:doppler-points("doppler_"+key+"_points"),label:[实测],line:false),(points:doppler-points("doppler_"+key+"_line"),label:[带截距线性比较],marks:false,color:red)),x-label:[朝声源为正v/(m/s)],y-label:[实际f/Hz])
 [频率斜率 #result("doppler_"+key+"_slope") Hz/(m/s)，截距 #result("doppler_"+key+"_intercept") Hz，R²=#result("doppler_"+key+"_r2")；声速 #result("doppler_"+key+"_c") m/s，温度参考 #result("doppler_theory_c") m/s，绝对百分差 #result("doppler_"+key+"_error_pct")%。]
}
反射精确变换拟合声速 #result("doppler_reflection_exact_c") m/s；反射模式 #f("reflection_model")（1课程低速近似、2精确变换）。低速直线拟合在非低速时有系统偏差，不能仅看R²就称精确规律。
#subsection[实验二：自由落体完整记录与选区]
#report-table(header:([实际t/s],[实际f/Hz],[选用0/1],[换算v/(m/s)]),rows:range(1,count("fall_time_s")+1).map(i=>(reading("fall_time_s",i),reading("fall_frequency_hz",i),reading("fall_use",i),reading("doppler_fall_velocity_m_s",i))))
#doppler-plot(((points:doppler-points("doppler_fall_all_points"),label:[全部实际点],line:false),(points:doppler-points("doppler_fall_line"),label:[选区带截距拟合],marks:false,color:red)),x-label:[实际采样t/s],y-label:[v/(m/s)])
g=#result("doppler_fall_slope") m/s²，条件统计u=#result("doppler_fall_slope_u") m/s²；独立参考 #f("reference_g") m/s²，绝对百分差 #result("doppler_fall_g_error_pct")%。没有自动包含声速、时间、频率和夹角系统误差。
#subsection[实验三：弹簧简谐振动]
加挂砝码 #f("spring_added_kg") kg，伸长增量 #f("spring_extension_m") m，落锤振动质量 #f("spring_oscillator_kg") kg。静态k=#result("doppler_spring_k") N/m，忽略弹簧有效质量的理论ω0=#result("doppler_spring_theory_omega") rad/s。
#report-table(header:([实际t/s],[实际f/Hz],[换算v/(m/s)]),rows:range(1,count("spring_time_s")+1).map(i=>(reading("spring_time_s",i),reading("spring_frequency_hz",i),reading("doppler_spring_velocity_m_s",i))))
#doppler-plot(((points:doppler-points("doppler_spring_velocity_points"),label:[完整实际振动]),),x-label:[实际t/s],y-label:[朝声源为正v/(m/s)])
#report-table(header:([同相位累计周期号],[实际峰时刻/s]),rows:range(1,count("spring_peak_cycle")+1).map(i=>(reading("spring_peak_cycle",i),reading("spring_peak_time_s",i))))
T=#result("doppler_spring_period_s") s，ω=#result("doppler_spring_omega") rad/s，与理论绝对百分差 #result("doppler_spring_error_pct")%。峰位置须在本次序列内，累计周期差不能与采样点数混淆。
#subsection[实验四：滑轮系统参数与完整频率]
竖直M=#f("vertical_M_kg") kg，C=#f("vertical_friction")；水平直射/反射M分别 #f("horizontal_direct_M_kg")/#f("horizontal_reflect_M_kg") kg，水平C=#f("horizontal_friction")，θ=#f("horizontal_angle_deg")°；J/R²=#f("pulley_equivalent_kg") kg。
#report-table(header:([布局],[试次],[砝码m/kg],[实际t/s],[实际f/Hz],[选用0/1]),rows:range(1,count("newton_trial")+1).map(i=>(reading("newton_layout",i),reading("newton_trial",i),reading("newton_mass_kg",i),reading("newton_time_s",i),reading("newton_frequency_hz",i),reading("newton_use",i))))
#let group-count=int(report.fields.at("doppler_newton_group_count",default:"0"))
#for i in range(1,group-count+1) {
 let id=(if i < 10 {"0"} else {""})+str(i)
 subsection([布局 #reading("doppler_newton_layout",i) 试次 #reading("doppler_newton_trial",i)])
 doppler-plot(((points:doppler-points("doppler_newton_"+id+"_all_points"),label:[全部实际点],line:false),(points:doppler-points("doppler_newton_"+id+"_line"),label:[选区速度拟合],marks:false,color:red)),x-label:[实际t/s],y-label:[v/(m/s)])
 [m=#reading("doppler_newton_mass_kg",i) kg，模型质量比x=#reading("doppler_newton_ratio",i)，拟合a=#reading("doppler_newton_acceleration",i) m/s²，条件u=#reading("doppler_newton_acceleration_u",i) m/s²。]
}
#for (id,label) in (("01","竖直直射"),("02","选测水平直射"),("03","选测水平反射")) {
 let key="doppler_newton_layout_"+id
 subsection(text(label+"牛顿关系"))
 if report.plots.keys().contains(key+"_points") {
  doppler-plot(((points:doppler-points(key+"_points"),label:[各试次实际a],line:false),(points:doppler-points(key+"_line"),label:[a对质量比拟合],marks:false,color:red)),x-label:[含摩擦/等效质量的无量纲x],y-label:[a/(m/s²)])
  [斜率g=#result(key+"_slope") m/s²，条件u=#result(key+"_slope_u") m/s²，截距 #result(key+"_intercept") m/s²，R²=#result(key+"_r2")，独立g参考绝对百分差 #result(key+"_error_pct")%。]
 } else {[未提供本选测四组实际数据，不生成结果。]}
}
#section[分析与讨论]
比较直射/反射频移灵敏度与近似范围，说明红外转发作用；结合锁定、剩磁、端点失准和碰撞依据解释拟合区间。讨论简谐弹簧有效质量、静态标定和峰定位；牛顿模型中的摩擦、导轨倾斜、滑轮等效质量与共同声速误差会相关，条件拟合u不能替代完整误差预算。
#reflection()
#section[实验结论]
直射声速为 #result("doppler_direct_c") m/s，与温度参考值的绝对百分差为 #result("doppler_direct_error_pct")%；反射声速为 #result("doppler_reflection_c") m/s，绝对百分差为 #result("doppler_reflection_error_pct")%。结合实际速度范围比较两种声路的灵敏度与反射近似的适用性。

自由落体拟合得 $g$ 为 #result("doppler_fall_slope") m/s²，与独立参考的绝对百分差为 #result("doppler_fall_g_error_pct")%。弹簧静态劲度系数为 #result("doppler_spring_k") N/m，实测周期为 #result("doppler_spring_period_s") s，角频率为 #result("doppler_spring_omega") rad/s，与理论角频率的绝对百分差为 #result("doppler_spring_error_pct")%。

竖直滑轮系统的加速度—质量比回归斜率为 #result("doppler_newton_layout_01_slope") m/s²，截距为 #result("doppler_newton_layout_01_intercept") m/s²，$R^2=$#result("doppler_newton_layout_01_r2")。根据实际拟合方向、偏差与误差来源评价模型符合程度；水平选测仅在提供数据时报告对应结果，不预设验证成功。
#records()
