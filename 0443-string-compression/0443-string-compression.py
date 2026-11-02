class Solution:
    def compress(self, chars: list[str]) -> int:
         s = ""
         temp = []
         count = 0
         i = 0
         write = 0
         while i < len(chars):
            count = 1
            
            for j in range(i+1, len(chars)):
                if chars[i] == chars[j]:
                    s = chars[i]
                    count += 1
                else:
                    break
    
            chars[write] = chars[i]
            write += 1
            if count > 1:
                for digit in  str(count):
                    chars[write] = digit
                    write += 1
            i += count

         return write
