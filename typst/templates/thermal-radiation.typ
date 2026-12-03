#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)={let v=report.fields.at(key,default:"");let a=v.split(regex("[eE]"));if a.len()==2 {$#text(a.at(0)) times 10^(#text(str(int(a.at(1)))))$} else {text(v)}}
#let surfaces=(("black","黑面",blue),("smooth","光滑面",red),("rough","粗糙面",green))
#show: report-layout
#cover()
#section[实验目的]
比较辐射体表面颜色、粗糙度及温度与热辐射信号的关系，检验在本次几何条件下的四次方温度关系和距离传播规律；记录红外扫描成像，并讨论测温、屏蔽和探伤应用的条件。
#section[实验原理]
黑体辐射出射度 $M=sigma T^4$，讲义常数换算为 $sigma=5.673 times 10^(-8)$ W/(m²·K#super[4])。维恩关系 $lambda_(max)=b/T$，b=2897.8 μm·K。T须用K；输入摄氏度时不能直接取四次方。本实验记录的探测器输出为V，未标定为总辐射功率；表内$sigma T^4$是理论黑体出射度，不能把V直接标成W或W/m²。

固定几何条件下以输出对 $T^4$ 作带截距诊断，截距可反映背景或零位，未据此完成响应曲线、发射率或环境辐射的校准。同温度下光滑/黑面、粗糙/黑面的原始信号比仅为相对比较，须保证距离、接收角和仪器设置一致，不能默认黑面为绝对理想黑体或将信号比当严格绝对发射率。

距离组按贴近辐射体时的导轨示数作零点，$S=S_("读数")-S_0$，绘制P–S与P–1/S²。有限面积、近场、背景、视场和空气吸收可使平方反比失效，不强制回归过原点或认定每一距离段均符合点源模型。
#section[实验仪器]
DHRH-I测试仪、三种表面辐射立方体、热电堆红外传感器、60cm导轨及扫描架。讲义原图给辐射体温度不超过100℃。传感器输出按原表V录入，软件已换算的输出不能重复乘灵敏度。改变温度后待稳定，避免触碰测试架造成干扰；高温时勿触碰或让传感器紧贴样品，保护光亮表面。
#section[实验内容]
固定探测距离 #f("temperature_distance_m") m，依次测三种表面各温度的输出，包含60、70、80℃附近实际温度以供相对比较。距离组实际稳定温度 #f("distance_temperature_c") ℃，零点导轨示数 #f("rail_zero_m") m，逐位置测三种表面。原文步骤强调黑面，记录表又列三面，本报告完整保留三面数据。

红外成像时逐横行扫描、等步长移动纵向位置，将原始图作为记录附件；若输入实际扫描点，报告只绘电压分布，不凭未经标定的电压反演温度。原文“由维恩计算峰值波长再绘图”是理论坐标变换，并非独立测得光谱峰位，不将该图声称为维恩定律的独立实验验证。
#section[数据记录与处理]
#subsection[三种表面的温度关系]
#report-table(size:8*tpt,inset:3*tpt,header:([温度/K],[$sigma T^4$/(W/m²)],[理论λmax/μm],[黑面/V],[光滑面/V],[粗糙面/V],[光滑/黑],[粗糙/黑]),rows:range(1,count("radiation_temperature_k")+1).map(i=>(reading("radiation_temperature_k",i),reading("radiation_exitance_w_m2",i),reading("radiation_peak_um",i),reading("temperature_black_v",i),reading("temperature_smooth_v",i),reading("temperature_rough_v",i),reading("radiation_smooth_ratio",i),reading("radiation_rough_ratio",i))))
#plot(surfaces.map(((key,label,color))=>(points:points("ir_temperature_"+key+"_points"),label:text(label),color:color)),x-label:[绝对温度/K],y-label:[传感器输出/V])
#plot(surfaces.map(((key,label,color))=>(points:points("ir_fourth_"+key+"_points"),label:text(label),color:color)),x-label:[$T^4/(10^8 upright(K)^4)$],y-label:[传感器输出/V])
#report-table(header:([表面],[斜率/(V/(10^8 K^4))],[截距/V],[R²]),rows:surfaces.map(((key,label,color))=>(text(label),result("ir_fourth_"+key+"_slope"),result("ir_fourth_"+key+"_intercept"),result("ir_fourth_"+key+"_r2"))))
#plot(surfaces.map(((key,label,color))=>(points:points("ir_wien_"+key+"_points"),label:text(label),color:color)),x-label:[由b/T计算的峰值波长/μm],y-label:[实测传感器输出/V])
#subsection[60、70、80℃附近的相对信号]
#report-table(header:([目标/℃],[实际温度/K],[光滑/黑],[粗糙/黑]),rows:(60,70,80).map(t=>{let key=str(t);if report.fields.at("radiation_target_"+key+"_k",default:"")=="" {(text(key),[未测，不插值],[—],[—])} else {(text(key),result("radiation_target_"+key+"_k"),result("radiation_smooth_ratio_"+key),result("radiation_rough_ratio_"+key))}}))
仅匹配目标温度±0.05K内的实际点，未记录时显示未测；不按拟合曲线代填。原始信号若有偏置，比例可能超出通常发射率范围，应检查背景与零位，不能把数值强行截断至0–1。
#subsection[空气中距离传播]
#report-table(size:8*tpt,inset:3*tpt,header:([导轨示数/m],[实际S/m],[1/S² / 1/m²],[黑面/V],[光滑面/V],[粗糙面/V]),rows:range(1,count("rail_position_m")+1).map(i=>(reading("rail_position_m",i),reading("radiation_distance_m",i),reading("radiation_inverse_m2",i),reading("distance_black_v",i),reading("distance_smooth_v",i),reading("distance_rough_v",i))))
#plot(surfaces.map(((key,label,color))=>(points:points("ir_distance_"+key+"_points"),label:text(label),color:color)),x-label:[相对零点的实际距离/m],y-label:[传感器输出/V])
#plot(surfaces.map(((key,label,color))=>(points:points("ir_inverse_"+key+"_points"),label:text(label),color:color)),x-label:[距离平方倒数/1/m²],y-label:[传感器输出/V])
#report-table(header:([表面],[斜率],[截距/V],[R²]),rows:surfaces.map(((key,label,color))=>(text(label),result("ir_inverse_"+key+"_slope"),result("ir_inverse_"+key+"_intercept"),result("ir_inverse_"+key+"_r2"))))
#subsection[红外扫描成像与原始附件]
样品设置温度 #f("scan_temperature_c") ℃（未做时字段为0，不能据此认定测过0℃样品）。请在原始记录附件中保存实际软件成像图、坐标方向、步长和仪器设置。
#if count("scan_voltage_v")>0 {
 report-table(size:8*tpt,inset:3*tpt,header:([点],[x/mm],[y/mm],[原始输出/V]),rows:range(1,count("scan_voltage_v")+1).map(i=>(text(str(i)),reading("scan_x_mm",i),reading("scan_y_mm",i),reading("scan_voltage_v",i))))
 let palette=(blue,rgb("#4070d0"),purple,rgb("#d04070"),red)
 let series=range(1,count("scan_voltage_v")+1).map(i=>(points:((float(report.fields.at(ix("scan_x_mm",i))),float(report.fields.at(ix("scan_y_mm",i)))),),label:[],line:false,mark:"square",color:palette.at(calc.min(4,int(calc.floor(float(report.fields.at(ix("ir_scan_normalized",i)))*5))))))
 plot(series,x-label:[实际横坐标/mm],y-label:[实际纵坐标/mm])
 [蓝到红表示本次实测电压从 #result("ir_scan_min_v") V 到 #result("ir_scan_max_v") V 的五级相对色标；若全相等用中间色。只标实际点，不插值，不补未测网格，也不称为温度图。]
} else {[未提供扫描点；请用实际原始热成像附件记录，不自动生成样品图。]}
#section[讨论与分析]
以相同距离与温度比较表面辐射信号，解释背景、有限带宽和视场影响；用回归残差评价四次方温度关系及平方反比的适用距离。理论$sigma T^4$与b/T均不是独立测量值，未据此反算绝对发射率或测得斯特藩常数。本实验未自动合成传感器灵敏度、温度和位置的完整不确定度。请联系实际附件讨论测温精度、热成像、辐射屏蔽及无损探伤，不能将未经标定的信号图当绝对温度分布。
#reflection()
#section[实验结论]
三种表面温度关系及距离关系见实测曲线和回归表；60/70/80℃附近实际信号比见上表。请据现场测量、残差和实际扫描附件填写结论，不预填定律验证成功。
#records()
