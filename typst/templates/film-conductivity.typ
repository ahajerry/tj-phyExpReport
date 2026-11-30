#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)={let v=report.fields.at(key,default:"");let a=v.split(regex("[eE]"));if a.len()==2 {$#text(a.at(0)) times 10^(#text(str(int(a.at(1)))))$} else {text(v)}}
#show: report-layout
#cover()
#section[实验目的]
用四探针伏安法测硅片、铜薄膜和实际选取半导体样品的电阻率与电导率；比较同材料不同尺寸经修正后的结果，测大硅片五点不均匀度；用高阻计/伏安法测绝缘体体电阻率、表面电阻及氧化铝薄膜随温度的特性。
#section[实验原理]
四探针分离供电与测压电极，减小接触和引线电阻影响。每种样品至少八个点，拟合 $V=k I+b$，原始mV/mA的比值即Ω。半无限体用探头实际标定C：$rho=C k$；有限厚度及形状用 $rho=C k G D$。等距薄片满足$W/S < 0.5$且忽略探针几何修正时，用 $rho=(pi/ln 2) k W D$，W转cm。体电阻率Ω·cm，电导率 $sigma=100/rho$ S/m；已知薄膜厚度时方阻数值为ρ/W（W用cm）。

讲义附录给G(W/S)及形状、位置修正D；本报告保留实际查表值和方法选择，不自动填1、猜测样品几何或外推表外系数。原文探针C的排印、标注单位及S=1mm时给出的约6.28数值与通用式换算存在不一致，故不把6.28默认为cm，而以实际探头标定证书的C(cm)输入为准。方法3未使用C，明确采用等距薄片近似；若此条件不成立，应采用实测标定及相应修正。

五点不均匀度按讲义 $E=(rho_(max)-rho_(min))/(0.5(rho_(max)+rho_(min))) times 100%$。样本标准差与均值标准误差分开，不将五个空间点的分散性等同于单点完整测量误差。

绝缘体体电阻率 $rho_V=(K_V/t)R_V$，$K_V=pi(D/2+B g/2)^2$；表面电阻按讲义 $R_S=K_S R$，$K_S=pi(D+g/2)/g$。D、g用cm，t用cm。B是有效面积系数，薄膜取0、块材按g/t查表。正文用的D与四探针形状修正D是不同物理量，不能混用。每种接线及稳定温度独立拟合U对I，保留零点截距，pA换成A后求Ω。
#section[实验仪器]
功能薄膜测试台及特性仪、四探针头、高阻计、三电极绝缘测试盒、加热装置。四探针先接触后加电，避免火花，适度接触；温度不超过讲义150℃。高阻测试每次改变电压均须等待足够时间，注意泄漏、屏蔽与接地。电压档、表盘兆欧读数和倍率必须保留，不能重复换算。
#section[实验内容]
样品材料编码1硅、2铜膜、3其他；实际材质、形状、探头标定和查表位置需附原始记录。至少包括同材料不同尺寸样品及铜膜，每样至少八个伏安点；对指定大硅片记录五个科学分布的实际坐标和读数。按体/表面电极接线，分别在稳定温度下测绝缘体伏安关系，至少三个温度形成体电阻率温度曲线。

讲义要求多电压伏安测量，高阻计却仅列五个电压档；本系统对四探针落实每样至少八点，对每种绝缘体接线/温度至少三个实际档位作带截距拟合，不凭空补八个档位。若使用独立可调电源和电流测量，可录入更多实际点。直接表盘换算组为选测，未测保持零行；这组不伪装成独立电流读数。
#section[数据记录与处理]
#subsection[样品及实际修正系数]
#report-table(size:8*tpt,inset:3*tpt,header:([样品号],[材料码],[尺寸/mm],[方法码],[S/mm],[W/μm]),rows:range(1,count("sample_id")+1).map(i=>(reading("sample_id",i),reading("material_code",i),reading("sample_size_mm",i),reading("method_code",i),reading("probe_spacing_mm",i),reading("thickness_um",i))))
#report-table(size:8*tpt,inset:3*tpt,header:([样品号],[实际C/cm],[查表G],[查表D],[所用等效因子/cm]),rows:range(1,count("sample_id")+1).map(i=>(reading("sample_id",i),reading("probe_c_cm",i),reading("thickness_g",i),reading("shape_d",i),reading("film_effective_factor_cm",i))))
方法码1半无限体（G=D=1）；2有限厚度ρ=C k G D；3薄片近似，不再乘G。方法3的C为0时表示未使用，不是把探针系数测得为零。请附G/D来源、厚度和形状、测量位置、探头型号；不同尺寸比较须对应同材质和工况。
#subsection[全部四探针原始伏安点]
#report-table(size:8*tpt,inset:3*tpt,header:([样品号],[电流/mA],[电压/mV]),rows:range(1,count("iv_sample_id")+1).map(i=>(reading("iv_sample_id",i),reading("iv_current_ma",i),reading("iv_voltage_mv",i))))
#for i in range(1,count("sample_id")+1) {
 let id=str(int(float(report.fields.at(ix("sample_id",i)))))
 subsection(text("样品"+id+"：拟合与电阻率"))
 plot(((points:points("film_sample_"+id+"_points"),label:[实测],line:false),(points:points("film_sample_"+id+"_line"),label:[带截距拟合],marks:false,color:red)),x-label:[外探针电流/mA],y-label:[内探针电压/mV])
 [斜率 #result("film_sample_"+id+"_slope") Ω，截距 #result("film_sample_"+id+"_intercept") mV，R²=#result("film_sample_"+id+"_r2")；ρ=#reading("film_sample_rho_ohm_cm",i) Ω·cm，回归分量u(ρ)=#result("film_sample_"+id+"_rho_u") Ω·cm，σ=#reading("film_sample_sigma_s_m",i) S/m。]
 if float(report.fields.at(ix("thickness_um",i)))>0 {[按该厚度换算方阻 #reading("film_sample_sheet_ohm",i) Ω；不将半无限厚度未知样品强行换算为方阻。]}
}
#subsection[大硅片五点均匀性]
对应样品编号 #f("uniform_sample_id")；请用实际坐标证明选点分布，不以重复同一点代替断面测量。
#report-table(size:8*tpt,inset:3*tpt,header:([点],[x/mm],[y/mm],[I/mA],[V/mV],[ρ/(Ω·cm)]),rows:range(1,6).map(i=>(text(str(i)),reading("uniform_x_mm",i),reading("uniform_y_mm",i),reading("uniform_current_ma",i),reading("uniform_voltage_mv",i),reading("film_uniform_rho_ohm_cm",i))))
均值 #result("film_uniform_mean") Ω·cm，样本标准差 #result("film_uniform_sd") Ω·cm，均值标准误差 #result("film_uniform_sem") Ω·cm；按讲义不均匀度 #result("film_uniform_e_percent")%。本式分母是极值的算术平均，不是极值之和。
#subsection[绝缘体电极几何]
保护电极直径D=#f("electrode_diameter_cm") cm，间距g=#f("electrode_gap_cm") cm，厚度t=#f("insulator_thickness_um") μm，B=#f("electrode_b")。有效面积KV=#result("film_volume_area_cm2") cm²，表面电极因子KS=#result("film_surface_factor")。
#subsection[绝缘体全部原始读数及逐点换算]
类型1为体电流、2为表面电流；最后一列类型1为Ω·cm，类型2为Ω。实际材料名称、绝缘表面处理、电极接线及稳定等待时间见原始附件。
#report-table(size:8*tpt,inset:3*tpt,header:([类型],[温度/℃],[U/V],[I/pA],[U/I/Ω],[逐点修正结果]),rows:range(1,count("insulator_kind")+1).map(i=>(reading("insulator_kind",i),reading("insulator_temperature_c",i),reading("insulator_voltage_v",i),reading("insulator_current_pa",i),reading("film_insulator_r_ohm",i),reading("film_insulator_corrected",i))))
#for i in range(1,int(report.fields.at("film_high_group_count"))+1) {
 let prefix="film_high_"+(if i < 10 {"0"} else {""})+str(i)
 subsection([接线类型 #reading("film_high_kind",i)，#reading("film_high_temperature_c",i) ℃])
 plot(((points:points(prefix+"_points"),label:[实测],line:false),(points:points(prefix+"_line"),label:[独立带截距拟合],marks:false,color:red)),x-label:[实际电流/pA],y-label:[施加电压/V])
 [拟合斜率 #result(prefix+"_slope") V/pA，截距 #result(prefix+"_intercept") V，R²=#result(prefix+"_r2")；电阻 #reading("film_high_r_ohm",i) Ω，修正结果 #reading("film_high_corrected",i)（类型1：Ω·cm；类型2：Ω）。]
}
#let scaled-temperature(key,label,unit)={
 let raw=points(key)
 let largest=calc.max(..raw.map(p=>calc.abs(p.at(1))))
 let exponent=if largest==0 {0} else {int(calc.floor(calc.log(largest,base:10)))}
 let scale=calc.pow(10,exponent)
 plot(((points:raw.map(p=>(p.at(0),p.at(1)/scale)),label:label),),x-label:[实际稳定温度/℃],y-label:[#label / ($10^#exponent$ #unit)])
}
#scaled-temperature("film_volume_temperature_points",[体电阻率],[Ω·cm])
#scaled-temperature("film_surface_temperature_points",[表面电阻],[Ω])
#if count("meter_voltage_v")>0 {
 subsection[选测：高阻计表盘读数的独立换算]
 [R(Ω)=原表MΩ读数×倍率×电压系数×10^6；电压系数10V为0.01、100V为0.1、250V为0.25、500V为0.5、1000V为1。不得把已经换算成Ω的结果再当MΩ读数。]
 report-table(size:7*tpt,inset:2*tpt,header:([类型],[温度/℃],[电压档/V],[原表/MΩ],[倍率],[电压系数],[R/Ω],[修正结果]),rows:range(1,count("meter_voltage_v")+1).map(i=>(reading("meter_kind",i),reading("meter_temperature_c",i),reading("meter_voltage_v",i),reading("meter_reading_mohm",i),reading("meter_multiplier",i),reading("film_meter_voltage_factor",i),reading("film_meter_r_ohm",i),reading("film_meter_corrected",i))))
}
#section[讨论与分析]
伏安斜率避免用单点电压偏置代替电阻。ρ的回归分量只计拟合残差，未包括探针标定、G/D查表、厚度、接触、位置、电极有效面积和温度稳定性。对比同材料不同尺寸是否因修正趋于一致，应结合实际样品匹配及误差；不得凭编号相同的材料码自动认定工艺相同。体电阻率、表面电阻、方阻和电导率具有不同量纲，不能混为同一数据列而省略单位。请比较高阻表盘换算与独立伏安测量，并讨论泄漏、电压依赖、时间效应和氧化铝传导机制，后者需附实际文献学习记录。
#reflection()
#section[实验结论]
各样品修正后ρ/σ、五点均匀性及绝缘体温度特性见实际表与图。请据查表来源、接线、稳定条件和误差预算评价结果，补充实际材料及样品位置记录，不自动生成材料导电机理结论。
#records()
