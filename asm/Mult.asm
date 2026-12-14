// 初期化
@R2
M=0
@i
M=0

(LOOP)
// ループ終了判定
@R0
D=M
@i
D=D-M
@END
D;JEQ

// ループ本体
@R1
D=M
@R2
M=D+M
@i
M=M+1
@LOOP
0;JMP

// 終了 (無限ループ)
(END)
@END
0;JMP
