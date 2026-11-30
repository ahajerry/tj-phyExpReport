#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)={let raw=report.fields.at(key,default:"");let parts=raw.split(regex("[eE]"));if parts.len()==2 {$#text(parts.at(0)) times 10^(#text(str(int(parts.at(1)))))$} else {text(raw)}}
#show: report-layout
#cover()
#section[实验目的]
研究理想真空二极管空间电荷区的二分之三次方定律，测定电子比荷；通过肖特基零场外推与理查逊直线法测钨的电子逸出功；用磁控法测量比荷，并按等励磁电流平方间隔研究真空电子能量分布。
#section[实验原理]
空间电荷区采用讲义式(2)的带截距差分关系，拟合 $I_a=k U_a^(3/2)+b$，忽略细灯丝修正因子（β≈1），按式(3)计算 $e/m=(81 k^2 a^2)/(128 pi^2 epsilon_0^2 l^2)$。a 为阳极内半径，l 为有效长度，$epsilon_0=8.85 times 10^(-12)$ F/m；电流拟合使用 A。只能对实际选定线性段求斜率，不对饱和区强制使用该规律。

五档灯丝温度按 $T=920+1600 I_F$（IF 用 A）。先拟合 $log_(10) I_a=k_s sqrt(U_a)+b_s$，截距为零场 $log_(10) I$，再拟合 $log_(10)(I/T^2)=k_R/T+b_R$。依讲义 $phi=-k_R/5040$ V，逸出功数值为同值 eV。所有对数电流均先将 μA 转 A；不把高电压实测电流直接当零场发射电流。

磁控曲线的平台与陡降段各作直线延长，交点给出临界励磁电流 Ic。拟合 $U_a=K I_c^2+b$，$e/m=8K/(a^2 K_B^2)$。其中 $K_B=(mu_0 N)/(2(r_2-r_1)) ln((r_2+sqrt(r_2^2+l_c^2))/(r_1+sqrt(r_1^2+l_c^2)))$，$mu_0=4 pi times 10^(-7)$ H/m；lc 是线圈半长度，不能与阳极长度混用。

零阳极电压时，电子动能筛选阈值与 Is² 成正比。将励磁电流平方的变化范围等分 20 段，共 21 点，求 IPi/IP0 和相邻差分 $(I_(P,i+1)-I_(P,i))/I_(P,0)$。差分保留符号，不取绝对值，也不把仪器噪声强制变成单调分布。
#section[实验仪器]
理想真空二极管、金属电子逸出功实验仪、电压/电流传感器、励磁线圈与 PASCO 850 接口。讲义仪器表上限 0.80 A，步骤用 800 mA，注意事项另列 0.56–0.76 A，存在原文冲突；供电条件须由现场教师按实际管型核定，不因网站接受数据而认定某设置可操作。换灯丝电流后按讲义预热约 5 min，保护玻璃管，未测量时关闭灯丝。
#section[实验内容]
记录全部实际曲线，观察空间电荷与饱和区域。指定伏安线性段；五档灯丝分别测正阳极电压、电流并作零场外推。2/3/4/5 V 下扫描励磁电流，分别指定平台和陡降段，检查两延长线交点是否合理；若没有可辨线性段，应重测或重新选段。零阳极电压、恒定灯丝条件下测 21 个等 Is² 点。预备性电子运动观察和自选拓展请用实际记录、图片与讨论补充。
#section[数据记录与处理]
#subsection[空间电荷区伏安特性]
实际灯丝电流 #f("iv_filament_ma") mA，换算温度 #result("iv_temperature_k") K。阳极长度 #f("anode_length_mm") mm，内半径 #f("anode_radius_mm") mm；选用第 #f("iv_fit_start") 至 #f("iv_fit_end") 行拟合。
#report-table(size:8*tpt,inset:3*tpt,header:([Ua/V],[$U_a^(3/2)$],[Ia/μA],[Ia/A]),rows:range(1,count("iv_voltage_v")+1).map(i=>(reading("iv_voltage_v",i),reading("iv_power_3_2",i),reading("iv_current_ua",i),reading("iv_current_a",i))))
#plot(((points:points("iv_all_points"),label:[全部实测点],line:false),(points:points("iv_line"),label:[所选区间拟合],marks:false,color:red)),x-label:[$U_a^(3/2)$],y-label:[Ia/A])
斜率 #result("iv_slope")，截距 #result("iv_intercept") A；比荷=(#result("iv_em") ± #result("iv_em_u")) C/kg，相对实填参考值 #f("reference_em") C/kg 的百分差 #result("iv_em_error_percent")%。
#subsection[五档温度的肖特基零场外推]
#report-table(size:8*tpt,inset:3*tpt,header:([Ua/V],[$sqrt(U_a)$],[550mA/μA],[600mA/μA],[650mA/μA],[700mA/μA],[750mA/μA]),rows:range(1,count("heat_voltage_v")+1).map(i=>(reading("heat_voltage_v",i),reading("heat_root_voltage",i),reading("heat_current_550_ua",i),reading("heat_current_600_ua",i),reading("heat_current_650_ua",i),reading("heat_current_700_ua",i),reading("heat_current_750_ua",i))))
#for ma in (550,600,650,700,750) {
 let key="heat_"+str(ma)
 subsection(text(str(ma)+" mA：对数电流与零场外推"))
 report-table(size:8*tpt,inset:3*tpt,header:([$sqrt(U_a)$],[$log_(10)(I_a / upright(A))$]),rows:range(1,count("heat_voltage_v")+1).map(i=>(reading("heat_root_voltage",i),reading(key+"_log_current_a",i))))
}
#plot((550,600,650,700,750).enumerate().map(((i,ma))=>(points:points("heat_"+str(ma)+"_points"),label:text(str(ma)+" mA"),color:(blue,red,green,purple,orange).at(i))),x-label:[$sqrt(U_a)$],y-label:[$log_(10)(I_a / upright(A))$])
#report-table(size:8*tpt,inset:3*tpt,header:([IF/mA],[T/K],[1/T / 1/K],[外推斜率],[零场lg(I/A)],[lg(I/T²)]),rows:(550,600,650,700,750).enumerate().map(((i,ma))=>(text(str(ma)),reading("heat_temperature_k",i+1),reading("heat_inverse_temperature",i+1),result("heat_"+str(ma)+"_slope"),reading("heat_log_zero_a",i+1),reading("heat_richardson_y",i+1))))
#plot(((points:points("richardson_points"),label:[零场外推结果],line:false),(points:points("richardson_line"),label:[理查逊拟合],marks:false,color:red)),x-label:[1/T / 1/K],y-label:[lg(I/T²)])
理查逊斜率 #result("richardson_slope") K，截距 #result("richardson_intercept")；逸出电势 #result("work_ev") V，逸出功=(#result("work_ev") ± #result("work_ev_u")) eV，讲义钨参考值 #f("reference_work_ev") eV，百分差 #result("work_error_percent")%。
#subsection[磁控临界电流与电子比荷]
灯丝 #f("magnetic_filament_ma") mA；线圈总匝数 #f("coil_turns")，半长度 #f("coil_half_length_mm") mm，内外半径 #f("coil_inner_mm") / #f("coil_outer_mm") mm；中心磁场系数 #result("coil_t_per_a") T/A。
#report-table(size:8*tpt,inset:3*tpt,header:([Is/A],[Ua=2V/μA],[Ua=3V/μA],[Ua=4V/μA],[Ua=5V/μA]),rows:range(1,count("magnetic_coil_a")+1).map(i=>(reading("magnetic_coil_a",i),reading("magnetic_current_2_ua",i),reading("magnetic_current_3_ua",i),reading("magnetic_current_4_ua",i),reading("magnetic_current_5_ua",i))))
#for v in (2,3,4,5) {
 let key="magnetic_"+str(v)
 subsection(text(str(v)+" V：平台—陡降延长线交点"))
 [平台第 #f(key+"_plateau_start") 至 #f(key+"_plateau_end") 行，陡降第 #f(key+"_drop_start") 至 #f(key+"_drop_end") 行。平台斜率/截距 #result(key+"_plateau_slope") / #result(key+"_plateau_intercept")，陡降斜率/截距 #result(key+"_drop_slope") / #result(key+"_drop_intercept")。]
 plot(((points:points(key+"_all_points"),label:[实测点]),(points:points(key+"_plateau_line"),label:[平台延长线],color:red,marks:false),(points:points(key+"_drop_line"),label:[陡降延长线],color:green,marks:false)),x-label:[Is/A],y-label:[Ia/μA])
}
#report-table(header:([Ua/V],[Ic/A],[Ic²/A²]),rows:range(1,5).map(i=>(reading("magnetic_critical_voltage",i),reading("magnetic_critical_a",i),reading("magnetic_critical_square",i))))
#plot(((points:points("magnetic_result_points"),label:[临界点],line:false),(points:points("magnetic_result_line"),label:[带截距拟合],marks:false,color:red)),x-label:[Ic²/A²],y-label:[Ua/V])
斜率 K=#result("magnetic_result_slope") V/A²，截距 #result("magnetic_result_intercept") V；电子比荷=(#result("magnetic_em") ± #result("magnetic_em_u")) C/kg，百分差 #result("magnetic_em_error_percent")%。
#subsection[零阳极电压下电子能量分布]
灯丝 #f("energy_filament_ma") mA，IP0=#result("energy_zero_ua") μA；目标平方电流间隔 #result("energy_square_step") A²。录入保留实际励磁读数，等 Is² 检查允许 1 mA 读数修约及步长的 1%，不自动重采样。
#report-table(size:8*tpt,inset:3*tpt,header:([i],[Is/mA],[Is²/A²],[IPi/μA],[IPi/IP0],[IP(i+1)−IPi/μA],[差分/IP0]),rows:range(1,22).map(i=>(text(str(i)),reading("energy_coil_ma",i),reading("energy_square_a2",i),reading("energy_current_ua",i),reading("energy_ratio",i),if i < 21 {reading("energy_difference_ua",i)} else {[—]},if i < 21 {reading("energy_difference_ratio",i)} else {[—]})))
#plot(((points:points("energy_ratio_points"),label:[IPi/IP0]),),x-label:[点序号 i],y-label:[IPi/IP0])
#plot(((points:points("energy_difference_points"),label:[相邻差分/IP0]),),x-label:[区间 i→i+1 的序号中点],y-label:[(IP(i+1)−IPi)/IP0])
差分按讲义 IP(i+1)−IPi，通常为负，末点没有下一个读数。横坐标序号对应等能量筛选间隔，不用励磁电流 Is 的等间隔代替 Is² 的等间隔。没有拟合费米函数或预填观测符合理论的结论。
#section[讨论与分析]
上述不确定度分别仅传播伏安斜率、理查逊最终拟合残差斜率、磁控 Ua–Ic² 斜率；没有合成电流/电压仪器、几何、β 近似、温度校准、各档零场截距与图解 Ic 的误差，不能称为完整测量不确定度。原始读数保留文本；未将线性区选择或多阶段外推误差隐藏在最终拟合精度中。

请结合残差说明空间电荷区的选择；肖特基外推能否忽略接触电位差；平台与陡降是否确有线性段；费米分布相似性与实际能量筛选有何限制？说明热电子材料要求、磁控应用及线圈中心磁场范围。温度—电流校准和速率分布等拓展须由实际测量提供，不自动生成。
#reflection()
#section[实验结论]
空间电荷法比荷 #result("iv_em") C/kg，磁控法比荷 #result("magnetic_em") C/kg；钨逸出功 #result("work_ev") eV。请根据实际曲线、选段、误差与仪器条件评价各方法，补充独立的观察结论。
#records()
