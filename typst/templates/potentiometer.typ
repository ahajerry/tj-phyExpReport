#import "base.typ": *
#import "charts.typ": *
#let result(key)=text(report.fields.at(key,default:""))
#let reading(key,i)=result(ix(key,i))
#show: report-layout
#cover()
#section[实验目的]
掌握补偿测量与工作电流标准化，测量两节电池及串联电动势、加载路端电压与内阻；绘制电表校准曲线，理解准确度等级和实测刻度覆盖的区别。
#section[实验原理与仪器]
DH325十一米电阻线，每米10Ω、总110Ω，工作电源最大6V/30mA。实际室温须在10–35℃。标准电势按 $E_N(t)=E_N(20)-[40.6(t-20)+0.93(t-20)^2] times 10^(-6)$ V 修正。标准平衡长度Ls给实际梯度K=EN/Ls，未知电势E=KLx。加载电阻R后U=KL，内阻r=(E/U−1)R；负估计保留以提示电源漂移与读数问题。

每次测量检查标准化，记录本次实际Ls。0.2V/m和11m只能补偿2.2V，两节串联可能须重新标准化；本报告不将超量程长度缩短造数。梯度不得超过30mA对应0.3V/m。标准电池不能作为工作电源或用普通电压表直接加载测量。调节先串保护电阻，检流计由非线性低灵敏度逐步调平，接线与通断按现场指导。

校准示值误差=表指示值−电位差计参考值，修正值取反号。最大绝对误差/满量程×100%，依课程0.1、0.2、0.5、1、1.5、2.5、5七档求最小覆盖等级。仅代表已测刻度，不能替代全量程计量检定。选测电流I=U/R标准，选测电阻Rx=R标准×Lx/L标准电阻，共同梯度抵消，测量间须保持串联电流稳定。
#section[原始数据与处理]
室温 #f("room_c")℃，20℃标准电势 #f("standard_emf_20_v") V，修正EN=#result("pot_standard_v") V。
#report-table(header:([目标K/(V/m)],[理论Ls/m],[实际Ls/m],[实际K/(V/m)]),rows:range(1,count("standard_length_m")+1).map(i=>(reading("standard_target_v_m",i),reading("pot_standard_target_m",i),reading("standard_length_m",i),reading("pot_standard_actual_v_m",i))))
#report-table(header:([电池编号],[本次Ls/m],[开路L/m],[实际K/(V/m)],[E/V]),rows:range(1,count("cell_id")+1).map(i=>(reading("cell_id",i),reading("cell_standard_m",i),reading("cell_open_m",i),reading("pot_cell_k",i),reading("pot_cell_emf_v",i))))
串联E−(EA+EB)=#result("pot_series_difference_v") V。
#report-table(header:([电池],[本次Ls/m],[加载L/m],[外接R/Ω],[U/V],[r/Ω]),rows:range(1,count("loaded_cell_id")+1).map(i=>(reading("loaded_cell_id",i),reading("loaded_standard_m",i),reading("loaded_length_m",i),reading("loaded_external_ohm",i),reading("pot_loaded_v",i),reading("pot_internal_ohm",i))))
#for i in range(1,count("loaded_cell_id")+1){par(reading("pot_internal_warning",i))}
#for (key,unit) in (("voltage","V"),("current","mA")){
 if count(key+"_length_m")>0{
  par([#key 校准；满量程 #f(key+"_fullscale_"+(if key=="voltage" {"v"}else{"ma"})) #unit，表头等级 #f(key+"_nominal_class")%。])
  report-table(header:([示值],[本次Ls/m],[L/m],[参考值],[示值误差],[修正值]),rows:range(1,count(key+"_length_m")+1).map(i=>(reading(key+"_indicated_"+(if key=="voltage" {"v"}else{"ma"}),i),reading(key+"_standard_m",i),reading(key+"_length_m",i),reading("pot_"+key+"_reference",i),reading("pot_"+key+"_error",i),reading("pot_"+key+"_correction",i))))
  plot(((points:points("pot_"+key+"_points"),label:[实际示值误差]),),x-label:[待校表示值/#unit],y-label:[示值误差/#unit])
  par([已测最大绝对误差 #result("pot_"+key+"_max_error") #unit，满量程百分比 #result("pot_"+key+"_required_pct")%，最小覆盖等级 #result("pot_"+key+"_class")；#result("pot_"+key+"_nominal_check")。])
 }
}
选测电流标准电阻 #f("current_standard_ohm") Ω。
#if count("resistance_unknown_m")>0{report-table(header:([标准R/Ω],[标准电池Ls/m],[标准电阻L/m],[未知L/m],[Rx/Ω]),rows:range(1,count("resistance_unknown_m")+1).map(i=>(reading("resistance_standard_ohm",i),reading("resistance_standard_m",i),reading("resistance_ref_m",i),reading("resistance_unknown_m",i),reading("pot_resistance_ohm",i))))}
#section[分析与结论]
讨论标准化、电池温度修正、接触/热电势与负载稳定性；比较串联与两节单独电动势之和。校准曲线误差与修正方向相反，未测试的刻度不自动认为满足等级。标准源、均匀电阻线及平衡长度的不确定度未自动合成为完整不确定度。
#reflection()
#records()
