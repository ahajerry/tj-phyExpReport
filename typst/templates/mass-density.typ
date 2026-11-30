#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
测大/小气瓶的空气密度，由负表压与总质量拟合求空瓶质量和气体普适常数；标定力敏传感器，测三种规则柱、两种不规则固体及未知液体密度，比较方法和不确定度来源。
#section[实验原理]
理想气体$p V=(m/M) R T$，本次T=273.15+t K，空气M=#f("air_molar_g_mol") g/mol（课程28.8）。真空表记录相对当地大气p0的负表压p表，绝对p=p0+p表；拟合p表(Pa)对总质量m(kg)：$p_("表")=k m+C$，$R=k M V/T$，空瓶$m_0=(-C-p_0)/k$。残余真空时总质量仍含残余气体，不能当m0。以真实表压0时称量质量求ρ=(m常压−m0)/V，数值kg/m³等于g/L。

大瓶内径为外径均值减2倍壁厚均值，内高为总高均值减上下板厚均值，$V=pi d^2 h/4$；小瓶V按本瓶编号查表。标准态模式1用课程简化ρ标=ρ(1+0.003674t)；模式2按源文近似$rho_("标")=rho(101325/p_0)(1+0.003674t)(1+3p_("水汽")/(8p_0))$，水汽分压由实测相对湿度乘相应饱和压强，不自动查表。该公式为讲义近似，不把模式1说成已经校正湿度/气压。

气体拟合m0的不确定度保留斜率/截距协方差Cov(k,C)=−m均·u(k)²。几何量均值u含重复性和本次卡尺误差限/√3，再按独立尺寸偏导合成V；R包含拟合斜率、V和温度误差限项，ρ含拟合m0与V项。这里只是在质量坐标固定的回归条件下部分合成，未包括天平横坐标误差、气压/湿度/摩尔质量误差及共用卡尺系统相关；标准态u仅缩放ρ的部分u，不能称完整扩展不确定度。

传感器按F(N)对U(mV)带截距拟合，斜率k单位N/mV，灵敏度1/k单位mV/N。重新调零后用实际零点U0扣除：$F=k(U-U_0)$，不能将旧截距机械加到重新调零的读数上。规则圆柱质量F/g、几何体积πD²H/4后求密度；材质代码1铝合金、2黄铜、3不锈钢，参考分别2780/8500/7930kg/m³。

流体静力法ρ固=ρ水 A/(A−W)、ρ液=ρ水(A−L)/(A−W)，A/W/L分别是同一固体在空气/水/未知液体中扣本次各零点后的电压；共同标定斜率k抵消。水浮力和液体浮力均须正，物体须完全浸没且不触底。求ρ液时A同时出现在分子和分母，偏导合并一次而不是将两处A当独立；u包含各原始读数/独立零点及水密度输入u，不把已抵消的斜率误差再加入。气泡、吸水、表面张力、未完全浸没及重新调零的相关误差另需讨论。
#section[实验仪器与操作]
FD气体普适常数实验仪、旋片泵/真空表、大/小比重瓶、天平、卡尺、温度计；FD-SLM-A力敏密度仪、砝码、三规则柱、两不规则固体、水与待测液体。气体抽空和回气按现场阀门顺序，先关真空表右侧阀、记录，再关瓶阀后停泵，避免油倒流；少触瓶减少传热。固液仪预热15–20分钟，本次工作电压开始 #f("work_start_v") V、结束 #f("work_end_v") V、均值 #result("density_work_mean_v") V；轻放砝码、各环境正确调零，保持充分浸没且无气泡，实验后擦干样品。
#section[数据记录与处理]
气体始温 #f("gas_start_c")℃、末温 #f("gas_end_c")℃、均值 #result("density_gas_temperature_c")℃；实测当地大气 #f("ambient_pa") Pa，标准态模式 #f("gas_standard_mode")。相对湿度采用 #f("relative_humidity_pct")%、饱和水汽压 #f("saturation_vapor_pa") Pa（模式1未测填0不表示已测干燥）。
#subsection[大瓶实际尺寸]
#for (key,label) in (("diameter","外径"),("height","总高"),("wall","侧壁"),("top","上板"),("bottom","下板")) {
 report-table(header:(text(label+"实际读数/mm"),),rows:range(1,count("large_"+key+"_mm")+1).map(i=>(reading("large_"+key+"_mm",i),)))
 [#label 均值 #result("density_large_"+key+"_mean_mm") mm，均值合成u=#result("density_large_"+key+"_u_mm") mm。#parbreak()]
}
内径 #result("density_large_inner_d_mm") mm、内高 #result("density_large_inner_h_mm") mm；卡尺误差限 #f("caliper_delta_mm") mm，温度计误差限 #f("temperature_delta_c")℃，均按矩形分布处理。
#for (key,label) in (("large","大气瓶"),("small","小气瓶")) {
 subsection(text(label+"负压与称量"))
 [容积 #result("density_"+key+"_volume_ml") mL，u(V)=#result("density_"+key+"_volume_u_ml") mL；小瓶容积源于本次编号查表，不由此表气体数据反推。]
 report-table(header:([实际负表压/MPa],[实际总质量/g],[换算绝对压强/Pa]),rows:range(1,count(key+"_gauge_mpa")+1).map(i=>(reading(key+"_gauge_mpa",i),reading(key+"_total_g",i),reading("density_"+key+"_absolute_pa",i))))
 plot(((points:points("density_"+key+"_gas_points").map(p=>(p.at(0)*1000,p.at(1))),label:[实测],line:false),(points:points("density_"+key+"_gas_line").map(p=>(p.at(0)*1000,p.at(1))),label:[表压对总质量],marks:false,color:red)),x-label:[瓶与气体总质量/g],y-label:[表压/Pa])
 [k=#result("density_"+key+"_gas_slope") Pa/kg，C=#result("density_"+key+"_gas_intercept") Pa，R²=#result("density_"+key+"_gas_r2")；拟合空瓶质量 #result("density_"+key+"_empty_g") g，条件统计u=#result("density_"+key+"_empty_u_g") g；常压气体质量 #result("density_"+key+"_ambient_gas_g") g。]
 report-table(header:([R/J/(mol·K)],[R部分u],[R参考绝对差/%],[空气ρ/kg/m³],[ρ部分u]),rows:((result("density_"+key+"_R"),result("density_"+key+"_R_partial_u"),result("density_"+key+"_R_error_pct"),result("density_"+key+"_air_kg_m3"),result("density_"+key+"_air_u_kg_m3")),))
 [R参考按课程8.31J/(mol·K)。标准态ρ=#result("density_"+key+"_standard_kg_m3") kg/m³，部分u=#result("density_"+key+"_standard_partial_u_kg_m3") kg/m³，与课程1.293参考绝对百分差 #result("density_"+key+"_standard_error_pct")%。标准态温湿压误差未自动全部传播。]
}
#subsection[力敏传感器定标及重新调零]
采用g=#f("gravity_m_s2") m/s²。
#report-table(header:([标准砝码/g],[实际输出/mV]),rows:range(1,count("cal_mass_g")+1).map(i=>(reading("cal_mass_g",i),reading("cal_voltage_mv",i))))
#plot(((points:points("density_sensor_points"),label:[实际定标],line:false),(points:points("density_sensor_line"),label:[F对U],marks:false,color:red)),x-label:[实际电压/mV],y-label:[标准重力/N])
F对U斜率=#result("density_sensor_slope") N/mV，截距=#result("density_sensor_intercept") N；灵敏度=#result("density_sensitivity_mv_n") mV/N，统计u=#result("density_sensitivity_u_mv_n") mV/N。实际零点：空气 #f("air_zero_mv") mV、水浸 #f("water_zero_mv") mV、未知液浸 #f("liquid_zero_mv") mV；每个输出读数及独立零点误差限 #f("voltage_delta_mv") mV，净值电压u按√(2/3)倍误差限。共同零点或漂移相关性需要另评估。
#subsection[三规则圆柱]
#report-table(header:([材质代码],[空气原始U/mV],[F/N],[质量/g],[质量u/g]),rows:range(1,count("regular_material")+1).map(i=>(reading("regular_material",i),reading("regular_air_mv",i),reading("density_regular_force_n",i),reading("density_regular_mass_g",i),reading("density_regular_mass_u_g",i))))
#report-table(header:([材质代码],[实际直径/mm],[实际高度/mm]),rows:range(1,count("geometry_material")+1).map(i=>(reading("geometry_material",i),reading("geometry_diameter_mm",i),reading("geometry_height_mm",i))))
#report-table(header:([材质],[均直径/mm],[均高度/mm],[体积/mm³],[密度/kg/m³],[u(ρ)],[绝对差/%]),rows:range(1,count("regular_material")+1).map(i=>(reading("regular_material",i),reading("density_regular_diameter_mm",i),reading("density_regular_height_mm",i),reading("density_regular_volume_mm3",i),reading("density_regular_rho_kg_m3",i),reading("density_regular_rho_u_kg_m3",i),reading("density_regular_error_pct",i))))
#subsection[水/未知液中静力称衡]
稳定水温 #f("water_temperature_c")℃，本次查得ρ水=#f("water_density_kg_m3") kg/m³，输入标准u=#f("water_density_u_kg_m3") kg/m³（0表示未评估该项，不能称水密度绝对准确）。
#report-table(header:([材质2/3],[空气U/mV],[水中U/mV],[未知液U/mV],[空气F/N],[水中F/N],[液中F/N]),rows:range(1,count("hydro_material")+1).map(i=>(reading("hydro_material",i),reading("hydro_air_mv",i),reading("hydro_water_mv",i),reading("hydro_liquid_mv",i),reading("density_hydro_air_force_n",i),reading("density_hydro_water_force_n",i),reading("density_hydro_liquid_force_n",i))))
#report-table(header:([材质],[固体ρ/kg/m³],[固体u],[固体绝对差/%],[未知液ρ/kg/m³],[未知液u]),rows:range(1,count("hydro_material")+1).map(i=>(reading("hydro_material",i),reading("density_hydro_solid_kg_m3",i),reading("density_hydro_solid_u_kg_m3",i),reading("density_hydro_error_pct",i),reading("density_hydro_liquid_kg_m3",i),reading("density_hydro_liquid_u_kg_m3",i))))
两材质等给出的未知液密度均值 #result("density_liquid_mean_kg_m3") kg/m³，均值散布u=#result("density_liquid_repeat_u_kg_m3") kg/m³；共有水参考和调零误差不会因平均自动消失，此散布不等于完整合成u。
#section[分析与讨论]
分析气瓶体积、残余真空、温漂、表压与绝对压混淆对R和ρ的影响，比较标准态简化/湿压近似；说明定标方向、重新调零及共同斜率抵消。比较规则柱几何与水浸结果，检查气泡、接触、吸水及水温参考，明确本报告部分u遗漏的系统和相关项。
#reflection()
#section[实验结论]
按实际两瓶、三规则柱、两不规则固体与未知液体数据给出结果及测量条件，不以理论密度反推替代原始读数。
#records()
