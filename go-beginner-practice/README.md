# Go Beginner Practice

โฟลเดอร์นี้ทำไว้สำหรับฝึกเขียน Go แบบเริ่มจากศูนย์ โดยเน้นวิธีคิดแบบ `Sr. พา Jr. ทำงาน`

## เป้าหมาย

- ให้เขียนโปรแกรมเล็ก ๆ ได้จริง
- เข้าใจพื้นฐาน Go ทีละเรื่อง
- ฝึกอ่านโจทย์ แยกปัญหา และตรวจผลลัพธ์

## วิธีเริ่ม

1. ติดตั้ง Go ให้เรียบร้อย
2. เปิด terminal ในโฟลเดอร์นี้
3. ลองรันไฟล์ `main.go`
4. หรือเข้าไปฝึกตามโฟลเดอร์รายวัน
5. รันด้วยคำสั่ง:

```bash
go run main.go
```

## ลำดับการฝึกที่แนะนำ

1. แสดงข้อความด้วย `fmt.Println`
2. ใช้ตัวแปรเก็บข้อมูล
3. รับค่า input จากผู้ใช้
4. ใช้ `if / else`
5. ใช้ `for`
6. แยก logic ไปเป็นฟังก์ชัน

## โจทย์แรก

เขียนโปรแกรมรับชื่อและอายุ แล้วแสดงผลประมาณนี้:

```text
กรุณากรอกชื่อ: Beam
กรุณากรอกอายุ: 22
สวัสดี Beam, ปีนี้คุณอายุ 22 ปี
```

### Challenge เพิ่ม

- ถ้าอายุน้อยกว่า 18 ให้แสดง `ยังเป็นเยาวชน`
- ถ้าอายุ 18 ขึ้นไป ให้แสดง `บรรลุนิติภาวะแล้ว`

## วิธีคิดแบบ Sr.

- ทำให้รันได้ก่อน แล้วค่อยปรับให้อ่านง่าย
- ถ้าติด bug ให้เช็ก `input`, `logic`, `output`
- เขียนทีละส่วน อย่าพยายามทำทุกอย่างพร้อมกัน

## โครงสร้างที่แนะนำ

```text
go-beginner-practice/
  README.md
  main.go
  day-01/
    README.md
    main.go
  day-02/
    README.md
    main.go
  day-03/
    README.md
    main.go
```

## main.go ตัวอย่างเริ่มต้น

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go!")
}
```

## เป้าหมายของรอบแรก

- เข้าใจว่า `package main` คือจุดเริ่มต้นของโปรแกรม
- รู้จัก `func main()`
- รันโปรแกรมแรกให้ผ่านด้วยตัวเอง

## ขั้นถัดไป

หลังจากทำโจทย์แรกได้แล้ว ค่อยต่อด้วย:

1. บวกเลข 2 จำนวน
2. เลขคู่หรือเลขคี่
3. ตารางสูตรคูณ
4. ฟังก์ชันคำนวณพื้นที่

## กติกาฝึก

- ทุกโจทย์ทำ 2 รอบ
- รอบแรก เน้นให้เสร็จ
- รอบสอง เน้นให้โค้ดอ่านง่ายขึ้น

## แผนฝึก 3 วันแรก

### Day 01

- รู้จัก `package main`
- รู้จัก `fmt.Println`
- ลองประกาศตัวแปรพื้นฐาน

### Day 02

- รับค่า input ด้วย `fmt.Scanln`
- ใช้ `if / else`
- แสดงผลตามเงื่อนไข

### Day 03

- ใช้ `for`
- เขียนฟังก์ชันเล็ก ๆ
- แยก logic ออกจาก `main`

เริ่มได้จาก `main.go` ที่ราก หรือเข้าไปทำตามรายวันทีละโฟลเดอร์ก็ได้

## แผนฝึก 30 วัน

| Day | Topic |
| --- | --- |
| 01 | Hello, Go |
| 02 | Input And If |
| 03 | Loop And Function |
| 04 | Else If And Grade |
| 05 | Nested Conditions |
| 06 | Review Basic Logic |
| 07 | Mini Challenge 01 |
| 08 | Functions Deep Dive |
| 09 | Multiple Returns |
| 10 | Refactor With Functions |
| 11 | Array Basics |
| 12 | Slice Basics |
| 13 | Loop Through Slice |
| 14 | Map Basics |
| 15 | Struct Basics |
| 16 | Struct Methods |
| 17 | Error Handling |
| 18 | String Utilities |
| 19 | File Read |
| 20 | File Write |
| 21 | Package Mindset |
| 22 | Review Slice Map Struct |
| 23 | Debugging Practice |
| 24 | Build CLI Calculator |
| 25 | Build Todo CLI Part 1 |
| 26 | Build Todo CLI Part 2 |
| 27 | Grade Program Project |
| 28 | Student Manager Project |
| 29 | Refactor Old Code |
| 30 | Final Review |

แต่ละวันจะมี `README.md` อธิบายโจทย์ และ `main.go` เป็นจุดเริ่มต้นให้แก้ต่อเอง
