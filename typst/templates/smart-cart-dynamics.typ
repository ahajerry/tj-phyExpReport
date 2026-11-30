#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
熟悉PASCO智能小车与Capstone实际数据采集，比较位置/速度/加速度；研究不同拉力、不同质量的牛顿关系，测三类碰撞动量和动能变化；比较弹簧动态周期法、两侧双簧、单簧与同侧并联的等效劲度。
#section[实验原理]
匀速段位置对时间直线斜率给速度，与仪器实际速度均值比较；原始加速度单独保留，不把软件微分结果当独立无误差真值。匀加速位置$x=A+B t+C t^2$，a=2C。每次牵引实验用实际同一连续区间的平均力与二次位置拟合加速度。车上实测张力T与挂码重力不相同，不能直接用mg代替T；同车变张力作T对a拟合，斜率与天平质量比较。固定挂码变车质量时，张力仍随加速度变化，a对1/M图只在张力近似恒定时可解释为直线斜率等于张力，应同时检查实测张力变化。

碰撞两车速度使用同一坐标正方向。每次分别取前/后选区的实际平均速度，$p=m_r v_r+m_b v_b$，平动动能$E=(m_r v_r^2+m_b v_b^2)/2$；比较Δp、ΔE，初值为零时不计算以该初值为分母的百分数。弹性近似交换动量与动能、粘连后速度应接近共同速度p初/(mr+mb)；反冲由弹簧势能转为动能，初始平动能零而末态非零不能解释为总能量不守恒。动能表仅含两车平动，不自动包含轮转动、磁场/弹簧势能或其他损耗。恢复系数只在初始相对速度非零时计算，不凭指定碰撞类型强制结果为0或1。

两侧弹簧系统有效劲度为kA+kB，单簧相同时为2k0；两侧均提供恢复力，不能按串联计算。同侧并联也应为kA+kB。实际同相位跨越N完整周期得到T=(末峰−首峰)/N；以T²为x、$4pi^2 M_("eff")$为y带截距拟合，斜率为动态k。有效总质量为实际含挂钩/配重车质量加本次采用的弹簧有效总质量；0表示忽略并需讨论，不擅自把称得的弹簧物理质量当有效质量。

静态实际外保持拉力对同向位移带截距拟合，斜率为该布局k。本次力传感器零点 #f("force_zero_n") N；各图保留原始坐标零位，未把曲线强制过原点。拟合统计u只描述残差/均值散布，没有自动包含传感器标定、质量、微分、位移、选区及相关系统误差。
#section[实验仪器与操作]
红/蓝智能车、1.2m导轨、终止挡板、滑轮、托码、配重、细线、轻弹簧和Capstone。调平清洁导轨，连接正确车ID，空载归零，设置实际采样率/起止条件并保存Capstone原文件、CSV和日志截图。牛顿用传感器实测力，位置二次拟合与力统计选同一段；碰撞各类至少3次不同实际初速，记录含磁性端部附件的质量。碰撞不得用会伤力传感器的橡胶冲击端；反冲用弹簧杆，粘连用尼龙搭扣。弹簧按三种实际质量跨多个周期，静态逐级加载待稳定，分别测四种布局；保持防撞及防坠保护。
#section[数据记录与处理]
#subsection[预备匀速实际数据]
#report-table(header:([实际t/s],[位置/m],[仪器v/(m/s)],[仪器a/(m/s²)]),rows:range(1,count("pre_time_s")+1).map(i=>(reading("pre_time_s",i),reading("pre_position_m",i),reading("pre_velocity_m_s",i),reading("pre_acceleration_m_s2",i))))
#plot(((points:points("cart_pre_position_points"),label:[位置],line:false),(points:points("cart_pre_position_line"),label:[匀速段拟合],marks:false,color:red)),x-label:[实际t/s],y-label:[x/m])
#plot(((points:points("cart_pre_velocity_points"),label:[实际速度]),),x-label:[实际t/s],y-label:[v/(m/s)])
#plot(((points:points("cart_pre_acceleration_points"),label:[实际加速度]),),x-label:[实际t/s],y-label:[a/(m/s²)])
位置拟合v=#result("cart_pre_position_slope") m/s，实际v均值 #result("cart_pre_velocity_mean") m/s，两者差 #result("cart_pre_velocity_difference") m/s；实际a均值 #result("cart_pre_acceleration_mean") m/s²。
#subsection[牛顿完整原始序列]
类型1同车变拉力、2固定挂码变车质量；每类型和试次唯一。所有原始点保留，选用0只不参与本次拟合。
#report-table(header:([类型/次],[车M/kg],[挂码/kg],[t/s],[x/m],[原始F/N],[选用]),rows:range(1,count("newton_kind")+1).map(i=>([#reading("newton_kind",i)/#reading("newton_trial",i)],reading("newton_cart_kg",i),reading("newton_hanger_kg",i),reading("newton_time_s",i),reading("newton_position_m",i),reading("newton_force_n",i),reading("newton_use",i))))
#for i in range(1,int(report.fields.at("cart_newton_count"))+1){
 let id=(if i < 10 {"0"} else {""})+str(i);let key="cart_newton_"+id
 subsection([牛顿类型 #reading("cart_newton_kind",i) 试次 #reading("cart_newton_trial",i)])
 plot(((points:points(key+"_all_points"),label:[全部位置],line:false),(points:points(key+"_curve"),label:[选区二次拟合],marks:false,color:red)),x-label:[实际t/s],y-label:[位置/m])
 plot(((points:points(key+"_force_points"),label:[实际净牵引力]),),x-label:[实际t/s],y-label:[F/N])
 [实际M=#reading("cart_newton_mass_kg",i) kg，挂码=#reading("cart_newton_hanger_kg",i) kg；a=2C=#reading("cart_newton_acceleration",i) m/s²，所选力均值=#reading("cart_newton_force_mean_n",i) N，均值散布u=#reading("cart_newton_force_mean_u_n",i) N；F/a表观质量 #reading("cart_newton_apparent_mass_kg",i) kg。]
}
#subsection[同质量小车：T对a]
#plot(((points:points("cart_force_acceleration_points"),label:[各试次均值],line:false),(points:points("cart_force_acceleration_line"),label:[带截距拟合],marks:false,color:red)),x-label:[由位置二次拟合a/(m/s²)],y-label:[实际牵引力T/N])
斜率质量 #result("cart_force_acceleration_slope") kg，条件u=#result("cart_force_acceleration_slope_u") kg；天平独立参考 #f("reference_cart_kg") kg，绝对百分差 #result("cart_force_mass_error_pct")%。截距 #result("cart_force_acceleration_intercept") N用于讨论摩擦及零点，不自动解释为单一摩擦来源。
#subsection[固定挂码：a与1/M及实际张力]
#plot(((points:points("cart_inverse_mass_points"),label:[实测],line:false),(points:points("cart_inverse_mass_line"),label:[课程比较图],marks:false,color:red)),x-label:[实际车总质量倒数/(1/kg)],y-label:[a/(m/s²)])
#plot(((points:points("cart_variable_mass_force_points"),label:[各质量下实际张力],line:false),),x-label:[实际车总质量/kg],y-label:[T/N])
课程a对1/M拟合斜率 #result("cart_inverse_mass_slope") N，截距 #result("cart_inverse_mass_intercept") m/s²；须先检查张力是否近似不变，固定挂码不自动保证固定张力。
#subsection[三类碰撞完整同步原始记录]
#report-table(header:([类型/次],[mr/kg],[mb/kg],[t/s],[红v/(m/s)],[蓝v/(m/s)],[阶段]),rows:range(1,count("collision_kind")+1).map(i=>([#reading("collision_kind",i)/#reading("collision_trial",i)],reading("collision_red_kg",i),reading("collision_blue_kg",i),reading("collision_time_s",i),reading("collision_red_m_s",i),reading("collision_blue_m_s",i),reading("collision_phase",i))))
#for i in range(1,int(report.fields.at("cart_collision_count"))+1){
 let id=(if i < 10 {"0"} else {""})+str(i);subsection([碰撞类型 #reading("cart_collision_kind",i) 试次 #reading("cart_collision_trial",i)])
 plot(((points:points("cart_collision_"+id+"_red_points"),label:[红车]),(points:points("cart_collision_"+id+"_blue_points"),label:[蓝车],color:red)),x-label:[同步实际t/s],y-label:[同坐标有符号v/(m/s)])
 report-table(header:([红前],[蓝前],[红后],[蓝后],[恢复系数e]),rows:((reading("cart_collision_red_before",i),reading("cart_collision_blue_before",i),reading("cart_collision_red_after",i),reading("cart_collision_blue_after",i),reading("cart_collision_restitution",i)),))
 report-table(header:([初p/kg·m/s],[末p],[Δp],[Δp/abs(p初)/%]),rows:((reading("cart_collision_momentum_before",i),reading("cart_collision_momentum_after",i),reading("cart_collision_momentum_change",i),reading("cart_collision_momentum_change_pct",i)),))
 report-table(header:([初平动E/J],[末平动E/J],[ΔE/J],[ΔE/E初/%]),rows:((reading("cart_collision_energy_before_j",i),reading("cart_collision_energy_after_j",i),reading("cart_collision_energy_change_j",i),reading("cart_collision_energy_change_pct",i)),))
 [若完全粘连，守恒模型共同速度 #reading("cart_collision_common_inelastic_velocity",i) m/s；表中空百分数/e表示初始分母为零，不编造为0%。是否符合指定碰撞类型须据真实速度、误差与过程判断。]
}
#subsection[弹簧动态周期法]
采用两根弹簧有效质量总和 #f("spring_effective_total_kg") kg，0表示忽略该项。
#report-table(header:([实际车M/kg],[首峰/s],[末峰/s],[完整周期N],[T/s],[T²/s²],[有效总质量/kg]),rows:range(1,count("osc_cart_kg")+1).map(i=>(reading("osc_cart_kg",i),reading("osc_first_s",i),reading("osc_last_s",i),reading("osc_periods",i),reading("cart_osc_period_s",i),reading("cart_osc_period2_s2",i),reading("cart_osc_effective_kg",i))))
#plot(((points:points("cart_dynamic_spring_points"),label:[实际周期/质量],line:false),(points:points("cart_dynamic_spring_line"),label:[带截距拟合],marks:false,color:red)),x-label:[T²/s²],y-label:[$4pi^2 M_("eff")$/kg])
动态等效k=#result("cart_dynamic_spring_slope") N/m，条件统计u=#result("cart_dynamic_spring_slope_u") N/m；截距 #result("cart_dynamic_spring_intercept") kg，R²=#result("cart_dynamic_spring_r2")。
#for i in range(1,int(report.fields.at("cart_wave_count"))+1){let id=(if i < 10 {"0"} else {""})+str(i);subsection([实际完整振动波形，车总质量 #reading("cart_wave_mass_kg",i) kg]);plot(((points:points("cart_wave_"+id+"_points"),label:[原始实际波形]),),x-label:[实际t/s],y-label:[x/m])}
#if count("wave_cart_kg")==0 {[未输入完整振动长序列，请附本次Capstone实际波形与跨周期截图；未用模型生成波形补缺。]}
#subsection[四种静态弹簧布局]
#report-table(header:([布局1/2/3/4],[实际静态位移/m],[外保持拉力原始/N]),rows:range(1,count("static_layout")+1).map(i=>(reading("static_layout",i),reading("static_position_m",i),reading("static_force_n",i))))
#for (id,label) in (("01","两侧双簧"),("02","单簧A"),("03","单簧B"),("04","同侧并联")) {
 let key="cart_static_"+id;subsection(text(label));plot(((points:points(key+"_points"),label:[实测],line:false),(points:points(key+"_line"),label:[带截距拟合],marks:false,color:red)),x-label:[同向位移/m],y-label:[净外保持力/N]);[k=#result(key+"_slope") N/m，条件u=#result(key+"_slope_u") N/m，截距 #result(key+"_intercept") N。]
}
单簧和kA+kB=#result("cart_single_sum_k") N/m；两侧双簧与此和的绝对百分差 #result("cart_opposed_sum_error_pct")%，同侧并联与此和的绝对差 #result("cart_parallel_sum_error_pct")%，动态与静态两侧等效劲度绝对差 #result("cart_dynamic_static_error_pct")%。
#section[分析与讨论]
检查位置二次拟合、实测张力和质量条件；讨论轮转动、滑轮和摩擦如何影响表观质量与平动能。对三种碰撞分别判断动量、平动能变化，反冲能量来自哪里；分析两侧/并联弹簧等效及动态/静态差异。阻尼拓展须用实际幅值衰减与时间另建模型，不将理想周期模型自动当阻尼测量。
#reflection()
#section[实验结论]
按实际预备、牛顿、碰撞和弹簧数据给出结论及局限，保留全部原始记录和选区依据。
#records()
