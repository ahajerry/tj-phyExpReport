#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
了解光能→太阳能电池→电能→电解池→储氢→燃料电池→电能的转换链，测电解制氢与电量关系、燃料电池极化和功率曲线、太阳能电池输出及填充因子，区分理论能量、燃料利用率和实际效率。
#section[实验原理]
质子交换膜传导质子并隔离气体，电极/催化层和扩散层分别提供反应、导电和气体输运通道。燃料电池电化学反应发电，电解池则消耗电能制氢。活化、欧姆及浓差极化影响端电压，不从单条伏安曲线将这些机制强制分段拟合成已知结论。

法拉第关系$n_("H2")=I t/(2 F)$，讲义F=96500C/mol、标准摩尔体积22.4L。保留本课近似基准273.16K：
$ V_("H2")=22400 (I t)/(2 times 96500) (273.16+t_C)/273.16 times 101.325/P_("dry") $ mL。
温度输入℃，绝对压强kPa；这里tC为温度，I用A、计时用s。若按课程简化，Pdry就是实测大气压；若有独立测量，Pdry=P大气+液柱压差−水汽分压，不自动按海拔猜气压或默认做过水汽校正。氧气理论体积为氢气一半，水消耗量为It×18/(2F)mL。气体初末刻度之差是实际制氢量，不能把最终刻度直接当增量。

电解电压效率近似1.48/U，未乘实际法拉第产气效率。燃料电池恒流稳定供气时，利用率近似I输出/I电解，按讲义能量基准1.48V估计η=P输出/(1.48 I电解)。这不是整套光能输入到电能输出的总效率；储气释放、泄漏和暂态会破坏供气平衡。利用率超过1时保留原始比值、效率标模型不适用，不把异常截为100%。

燃料电池原始mV×mA要除1000才得mW；太阳能电池V×mA直接得mW，原表P=UI未完整标出前者换算。最大功率只取本次已测点；步长有限时不称连续曲线的精确最大值。光伏填充因子FF=P最大/(Voc Isc)，必须用相同光照条件下实测开路与短路值；没有辐照度与面积时不计算光电转换效率。
#section[实验仪器与操作]
燃料电池综合特性仪、PEM电解池、两气水塔、PEM燃料电池、太阳能板与配套光源、测试仪、电压电流表、可变负载及风扇。测试仪预热15分钟，燃料供气后约10分钟待电压稳定。使用去离子/二次蒸馏水，水位在上下限间，实验时关闭两塔连通管；气路先按讲义排净空气，电解电源极性正确，不向燃料电池输出端外加电源。电解池不超过6V/1A，电表25V/2A，可变负载最大1W。板和光源工作时勿触摸/淋水，结束切断电解电源及气路。

电解组按实际0.10–0.30A附近电流逐点测电压、初末氢气刻度和时间，产气稳定约1分钟后计时。燃料组实际电解供气电流 #f("fuel_supply_current_ma") mA，保持恒定、关闭风扇，先测开路，再从大负载逐步改变，每点等稳定后读数；高电流时避免骤降负载，平衡可能需约5分钟。太阳能组保持光照、板温及位置尽量一致，实际Voc/Isc分别测量，记录附件中的仪表档位和接线。
#section[数据记录与处理]
#subsection[电解制氢]
气温 #f("gas_temperature_c") ℃，大气压 #f("ambient_pressure_kpa") kPa、液柱压差 #f("gas_head_kpa") kPa、水汽分压 #f("gas_vapor_kpa") kPa，采用干气绝对压强 #result("fuel_dry_pressure_kpa") kPa。压差/水汽为0只代表采用讲义简化，不能声称已测得为零。
#report-table(size:7.5*tpt,inset:2*tpt,header:([I/A],[U/V],[t/s],[初/mL],[末/mL],[增量/mL],[It/C],[氢理论/mL],[氧理论/mL],[水消耗/mL],[气体误差/%],[电压效率/%]),rows:range(1,count("electro_current_a")+1).map(i=>(reading("electro_current_a",i),reading("electro_voltage_v",i),reading("electro_time_s",i),reading("electro_initial_ml",i),reading("electro_final_ml",i),reading("fuel_h2_measured_ml",i),reading("fuel_charge_c",i),reading("fuel_h2_theory_ml",i),reading("fuel_o2_theory_ml",i),reading("fuel_water_ml",i),reading("fuel_gas_error_pct",i),reading("fuel_electro_eta_pct",i))))
#if report.fields.at("fuel_faraday_fit")=="1" {
 plot(((points:points("fuel_faraday_points"),label:[实测制氢],line:false),(points:points("fuel_faraday_line"),label:[带截距诊断],marks:false,color:red)),x-label:[实际电量/C],y-label:[氢气体积增量/mL])
 [斜率 #result("fuel_faraday_slope") mL/C，截距 #result("fuel_faraday_intercept") mL，R²=#result("fuel_faraday_r2")；本次温压理论斜率 #result("fuel_theory_ml_per_c") mL/C。]
} else {
 plot(((points:points("fuel_faraday_points"),label:[实测制氢],line:false),),x-label:[实际电量/C],y-label:[氢气体积增量/mL])
 [实际电量均相同，不生成无横坐标方差的线性回归；请比较逐点理论/实测体积。本次理论斜率 #result("fuel_theory_ml_per_c") mL/C。]
}
气体误差为(实测−理论)/理论，有符号保留。电压效率可能受实际温度、反应条件和仪表误差影响，超常值须检查，不能直接写作能量守恒被破坏。
#subsection[燃料电池极化与功率]
独立实测开路电压 #f("fuel_voc_mv") mV。
#report-table(size:8*tpt,header:([U/mV],[I/mA],[P/mW],[I/I电解],[恒流供气效率/%],[适用状态]),rows:range(1,count("fuel_voltage_mv")+1).map(i=>(reading("fuel_voltage_mv",i),reading("fuel_current_ma",i),reading("fuel_fuel_power_mw",i),reading("fuel_utilization",i),if report.fields.at(ix("fuel_efficiency_pct",i),default:"")==""{[不适用]}else{reading("fuel_efficiency_pct",i)},reading("fuel_supply_state",i))))
#plot(((points:points("fuel_fuel_polarization_points"),label:[实际极化]),),x-label:[输出电流/mA],y-label:[输出电压/mV])
#plot(((points:points("fuel_fuel_power_points"),label:[实际输出功率]),),x-label:[输出电压/mV],y-label:[功率/mW])
已测点最大功率 #result("fuel_fuel_max_mw") mW，第 #result("fuel_fuel_max_row") 行，电压 #result("fuel_fuel_max_voltage") mV、电流 #result("fuel_fuel_max_current_ma") mA。
#if report.fields.at("fuel_at_max_efficiency_pct",default:"")=="" {[该点利用率超过1，恒流供气效率模型不适用，应检查储气/暂态/实际电解电流。]} else {[该点按稳定供气估计效率 #result("fuel_at_max_efficiency_pct")%。]}
#subsection[太阳能电池]
同光照条件独立实测开路电压 #f("solar_voc_v") V、短路电流 #f("solar_isc_ma") mA。
#report-table(header:([U/V],[I/mA],[P/mW]),rows:range(1,count("solar_voltage_v")+1).map(i=>(reading("solar_voltage_v",i),reading("solar_current_ma",i),reading("fuel_solar_power_mw",i))))
#plot(((points:points("fuel_solar_polarization_points"),label:[实际伏安]),),x-label:[输出电流/mA],y-label:[输出电压/V])
#plot(((points:points("fuel_solar_power_points"),label:[实际功率]),),x-label:[输出电压/V],y-label:[功率/mW])
已测点最大功率 #result("fuel_solar_max_mw") mW，第 #result("fuel_solar_max_row") 行，Um=#result("fuel_solar_max_voltage") V，Im=#result("fuel_solar_max_current_ma") mA；FF=#result("fuel_solar_ff")。若FF异常超过1，检查开短路测量时光照是否变化、仪表单位和功率点，不强行截断或拟合修正读数。
#section[讨论与分析]
用真实产气和电量比较法拉第关系，讨论气密、气体温压、液柱、水汽和读数零点。电解电压效率与实际气体产率不同，燃料供气效率也不同于电解—燃料往返效率，不能把两个不同工况的功率简单相除。讨论极化区、供气平衡、膜水合与排水、负载匹配及耐久性；光伏FF受板温、光照及负载步长影响。测量未自动合成时间、电流、电压、体积和环境的完整不确定度。
#reflection()
#section[实验结论]
按实际制氢误差、极化、已测点最大功率、适用时的供气效率及光伏FF填写，不默认理论定律已验证或将图示峰当实测。附实际接线、档位、气路和光照条件记录。
#records()
