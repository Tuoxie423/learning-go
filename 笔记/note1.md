## 笔记



1.  len(ch) == cap(ch) ：channel缓冲通道已满,再发送数据会阻塞，

      当 len(ch) == 0：通道为空，再接收数据会阻塞

2. 数据取完后，检测到channel通道已关闭（close()），for range 自动终止循环，不然会一直阻塞
